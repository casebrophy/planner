// Package recordingapp takes voice recordings in and plays them back.
package recordingapp

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/casebrophy/planner/app/sdk/errs"
	"github.com/casebrophy/planner/business/domain/rawinputbus"
	"github.com/casebrophy/planner/business/domain/recordingbus"
	"github.com/casebrophy/planner/business/sdk/sqldb"
	"github.com/casebrophy/planner/business/types/rawinputsource"
	"github.com/casebrophy/planner/business/types/rawinputstatus"
	"github.com/casebrophy/planner/foundation/logger"
	"github.com/casebrophy/planner/foundation/web"
)

const maxUploadBytes = 200 << 20

type app struct {
	log          *logger.Logger
	db           *sqlx.DB
	rawInputBus  *rawinputbus.Business
	recordingBus *recordingbus.Business
}

// create stores the request body as a recording and puts an item for it in the inbox.
// The caller may choose the id. Sending the same id again returns the recording that
// is already there, so a device that never saw the answer can safely repeat an upload.
// recorded_at dates a recording that waited on a device before it could be sent.
func (a *app) create(ctx context.Context, r *http.Request) web.Encoder {
	id := uuid.New()
	if v := r.URL.Query().Get("id"); v != "" {
		parsed, err := uuid.Parse(v)
		if err != nil {
			return errs.New(errs.InvalidArgument, err)
		}
		id = parsed
	}

	recordedAt, err := parseRecordedAt(r.URL.Query().Get("recorded_at"))
	if err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	body := http.MaxBytesReader(nil, r.Body, maxUploadBytes)

	existing, err := a.recordingBus.QueryByID(ctx, id)
	if err == nil {
		// Answering before the upload is finished can cut the connection, and the
		// device would never see that its recording is safe.
		_, _ = io.Copy(io.Discard, body)
		return toAppRecording(existing)
	}
	if !errors.Is(err, sqldb.ErrDBNotFound) {
		return errs.Newf(errs.Internal, "query by id: %s", err)
	}

	size, err := a.recordingBus.SaveAudio(id, body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return errs.Newf(errs.InvalidArgument, "the recording is larger than %d MB", maxUploadBytes>>20)
		}
		return errs.Newf(errs.Internal, "save audio: %s", err)
	}
	if size == 0 {
		a.removeAudio(ctx, id)
		return errs.Newf(errs.InvalidArgument, "the recording is empty")
	}

	rec, err := a.createRows(ctx, recordingbus.NewRecording{
		ID:          id,
		ContentType: audioContentType(r.Header.Get("Content-Type")),
		SizeBytes:   size,
	}, recordedAt)
	if err != nil {
		// The same upload finished twice at once. The other one owns the file now.
		if errors.Is(err, sqldb.ErrDBDuplicatedEntry) {
			existing, err := a.recordingBus.QueryByID(ctx, id)
			if err != nil {
				return errs.Newf(errs.Internal, "query by id: %s", err)
			}
			return toAppRecording(existing)
		}
		a.removeAudio(ctx, id)
		return errs.Newf(errs.Internal, "create: %s", err)
	}

	return toAppRecording(rec)
}

func (a *app) createRows(ctx context.Context, nr recordingbus.NewRecording, recordedAt *time.Time) (recordingbus.Recording, error) {
	tx, err := a.db.BeginTxx(ctx, nil)
	if err != nil {
		return recordingbus.Recording{}, err
	}
	defer func() { _ = tx.Rollback() }()

	inbox := rawinputstatus.Inbox
	ri, err := a.rawInputBus.CreateWithTx(ctx, tx, rawinputbus.NewRawInput{
		SourceType: rawinputsource.Voice,
		Status:     &inbox,
		CreatedAt:  recordedAt,
	})
	if err != nil {
		return recordingbus.Recording{}, err
	}

	nr.RawInputID = ri.ID
	rec, err := a.recordingBus.CreateWithTx(ctx, tx, nr)
	if err != nil {
		return recordingbus.Recording{}, err
	}

	return rec, tx.Commit()
}

func (a *app) removeAudio(ctx context.Context, id uuid.UUID) {
	if err := a.recordingBus.RemoveAudio(id); err != nil {
		a.log.Error(ctx, "recordingapp", "msg", "removing audio failed", "id", id, "error", err)
	}
}

func (a *app) audio(ctx context.Context, r *http.Request) web.Encoder {
	rec, errResp := a.recording(ctx, r, a.recordingBus.QueryByID)
	if errResp != nil {
		return errResp
	}

	audio := a.recordingBus.Audio(rec)
	return web.File{Path: audio.Path, ContentType: audio.ContentType}
}

func (a *app) transcribe(ctx context.Context, r *http.Request) web.Encoder {
	rec, errResp := a.recording(ctx, r, a.recordingBus.Retry)
	if errResp != nil {
		return errResp
	}

	return toAppRecording(rec)
}

func (a *app) recording(ctx context.Context, r *http.Request, fn func(context.Context, uuid.UUID) (recordingbus.Recording, error)) (recordingbus.Recording, *errs.Error) {
	id, err := uuid.Parse(web.Param(r, "recording_id"))
	if err != nil {
		return recordingbus.Recording{}, errs.New(errs.InvalidArgument, err)
	}

	rec, err := fn(ctx, id)
	if err != nil {
		if errors.Is(err, sqldb.ErrDBNotFound) {
			return recordingbus.Recording{}, errs.New(errs.NotFound, err)
		}
		return recordingbus.Recording{}, errs.Newf(errs.Internal, "recording: %s", err)
	}

	return rec, nil
}
