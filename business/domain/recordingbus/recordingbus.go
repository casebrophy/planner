// Package recordingbus keeps voice recordings and has them transcribed.
package recordingbus

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/casebrophy/planner/business/sdk/sqldb"
	"github.com/casebrophy/planner/business/types/recordingstatus"
	"github.com/casebrophy/planner/foundation/ffmpeg"
	"github.com/casebrophy/planner/foundation/logger"
)

const (
	maxAttempts         = 6
	playbackContentType = "audio/mpeg"

	// 16 kHz, 16-bit, mono.
	wavBytesPerMS = 32
)

type Storer interface {
	CreateWithTx(ctx context.Context, tx sqlx.ExtContext, rec Recording) error
	Update(ctx context.Context, rec Recording) error
	Complete(ctx context.Context, rec Recording) error
	QueryByID(ctx context.Context, id uuid.UUID) (Recording, error)
	QueryByRawInputIDs(ctx context.Context, ids []uuid.UUID) ([]Recording, error)
	QueryNextPending(ctx context.Context) (Recording, error)
}

// FileStorer keeps the audio. Original is the file as it was uploaded, playback is a
// copy every browser can play.
type FileStorer interface {
	Save(id uuid.UUID, r io.Reader) (int64, error)
	Remove(id uuid.UUID) error
	Original(id uuid.UUID) string
	Playback(id uuid.UUID) string
}

// Converter prepares audio for playing and for transcribing.
type Converter interface {
	ToWAV(ctx context.Context, src string, dst string) error
	ToPlayback(ctx context.Context, src string, dst string) error
}

// Transcriber turns a WAV file into text.
type Transcriber interface {
	Transcribe(ctx context.Context, wavPath string) (string, error)
}

type Business struct {
	log         *logger.Logger
	storer      Storer
	files       FileStorer
	converter   Converter
	transcriber Transcriber
}

// NewBusiness constructs the recording business. files may be nil for callers that
// only look recordings up.
func NewBusiness(log *logger.Logger, storer Storer, files FileStorer) *Business {
	return &Business{log: log, storer: storer, files: files}
}

// WithTranscription sets what TranscribeNext uses. transcriber may be nil when no
// server is configured: recordings are then kept and playable, but have no text.
func (b *Business) WithTranscription(converter Converter, transcriber Transcriber) {
	b.converter = converter
	b.transcriber = transcriber
}

// SaveAudio writes the uploaded audio to disk and returns its size.
func (b *Business) SaveAudio(id uuid.UUID, r io.Reader) (int64, error) {
	n, err := b.files.Save(id, r)
	if err != nil {
		return 0, fmt.Errorf("save audio[%s]: %w", id, err)
	}
	return n, nil
}

// RemoveAudio deletes audio whose recording could not be created.
func (b *Business) RemoveAudio(id uuid.UUID) error {
	if err := b.files.Remove(id); err != nil {
		return fmt.Errorf("remove audio[%s]: %w", id, err)
	}
	return nil
}

func (b *Business) CreateWithTx(ctx context.Context, tx sqlx.ExtContext, nr NewRecording) (Recording, error) {
	now := time.Now()
	rec := Recording{
		ID:          nr.ID,
		RawInputID:  nr.RawInputID,
		ContentType: nr.ContentType,
		SizeBytes:   nr.SizeBytes,
		Status:      recordingstatus.Pending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := b.storer.CreateWithTx(ctx, tx, rec); err != nil {
		return Recording{}, fmt.Errorf("create with tx: %w", err)
	}
	return rec, nil
}

func (b *Business) QueryByID(ctx context.Context, id uuid.UUID) (Recording, error) {
	rec, err := b.storer.QueryByID(ctx, id)
	if err != nil {
		return Recording{}, fmt.Errorf("query by id[%s]: %w", id, err)
	}
	return rec, nil
}

func (b *Business) QueryByRawInputIDs(ctx context.Context, ids []uuid.UUID) ([]Recording, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	recs, err := b.storer.QueryByRawInputIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("query by raw input ids: %w", err)
	}
	return recs, nil
}

// Audio returns the file to play: the playback copy, or the original until the copy
// has been made.
func (b *Business) Audio(rec Recording) Audio {
	if path := b.files.Playback(rec.ID); exists(path) {
		return Audio{Path: path, ContentType: playbackContentType}
	}
	return Audio{Path: b.files.Original(rec.ID), ContentType: rec.ContentType}
}

// Retry queues a recording for transcription again, for example after a failure or
// after changing the speech model. Text the user has corrected is not replaced.
func (b *Business) Retry(ctx context.Context, id uuid.UUID) (Recording, error) {
	rec, err := b.QueryByID(ctx, id)
	if err != nil {
		return Recording{}, fmt.Errorf("retry: %w", err)
	}

	rec.Status = recordingstatus.Pending
	rec.Error = nil
	rec.Attempts = 0
	rec.NextAttemptAt = nil
	if err := b.update(ctx, rec); err != nil {
		return Recording{}, fmt.Errorf("retry: %w", err)
	}
	return rec, nil
}

// TranscribeNext transcribes the oldest recording that is waiting. It returns false
// when there is none. A failed transcription is recorded on the recording and is not
// returned as an error.
func (b *Business) TranscribeNext(ctx context.Context) (bool, error) {
	rec, err := b.storer.QueryNextPending(ctx)
	if err != nil {
		if errors.Is(err, sqldb.ErrDBNotFound) {
			return false, nil
		}
		return false, fmt.Errorf("query next pending: %w", err)
	}

	if err := b.transcribe(ctx, &rec); err != nil {
		// A shutdown is not the recording's fault. It is picked up again on start.
		if ctx.Err() != nil {
			return false, ctx.Err()
		}

		b.log.Error(ctx, "recordingbus", "msg", "transcription failed", "id", rec.ID, "attempts", rec.Attempts+1, "error", err)
		if err := b.fail(ctx, rec, err); err != nil {
			return false, fmt.Errorf("fail[%s]: %w", rec.ID, err)
		}
	}

	return true, nil
}

// permanentError is a failure that trying again would not fix. Its message is shown
// to the user.
type permanentError string

func (e permanentError) Error() string { return string(e) }

const (
	errNotAudio      = permanentError("This file couldn't be read as audio.")
	errNotConfigured = permanentError("Transcription isn't set up on this server.")
)

func (b *Business) transcribe(ctx context.Context, rec *Recording) error {
	dir, err := os.MkdirTemp("", "recording-")
	if err != nil {
		return fmt.Errorf("temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	src := b.files.Original(rec.ID)
	if !exists(src) {
		return permanentError("The audio file is missing.")
	}

	wav := dir + "/audio.wav"
	if err := b.converter.ToWAV(ctx, src, wav); err != nil {
		if errors.Is(err, ffmpeg.ErrUnreadable) {
			b.log.Error(ctx, "recordingbus", "msg", "unreadable audio", "id", rec.ID, "error", err)
			return errNotAudio
		}
		return fmt.Errorf("convert to wav: %w", err)
	}

	info, err := os.Stat(wav)
	if err != nil {
		return fmt.Errorf("stat wav: %w", err)
	}
	duration := int(info.Size() / wavBytesPerMS)
	rec.DurationMS = &duration

	// Playing back should work even if transcribing doesn't, so do this first.
	if playback := b.files.Playback(rec.ID); !exists(playback) {
		tmp := playback + ".tmp"
		if err := b.converter.ToPlayback(ctx, src, tmp); err != nil {
			return fmt.Errorf("playback copy: %w", err)
		}
		if err := os.Rename(tmp, playback); err != nil {
			return fmt.Errorf("playback copy: %w", err)
		}
	}

	if b.transcriber == nil {
		return errNotConfigured
	}

	text, err := b.transcriber.Transcribe(ctx, wav)
	if err != nil {
		return fmt.Errorf("transcribe: %w", err)
	}

	rec.Status = recordingstatus.Done
	rec.Transcript = text
	rec.Error = nil
	rec.UpdatedAt = time.Now()
	if err := b.storer.Complete(ctx, *rec); err != nil {
		return fmt.Errorf("complete: %w", err)
	}
	return nil
}

func (b *Business) fail(ctx context.Context, rec Recording, cause error) error {
	rec.Status = recordingstatus.Pending
	rec.Attempts++

	msg := "Transcribing didn't work after several tries."
	var permanent permanentError
	if errors.As(cause, &permanent) {
		msg = permanent.Error()
	}

	if permanent != "" || rec.Attempts >= maxAttempts {
		rec.Status = recordingstatus.Failed
		rec.Error = &msg
		rec.NextAttemptAt = nil
		return b.update(ctx, rec)
	}

	next := time.Now().Add(ComputeBackoff(rec.Attempts))
	rec.NextAttemptAt = &next
	return b.update(ctx, rec)
}

func (b *Business) update(ctx context.Context, rec Recording) error {
	rec.UpdatedAt = time.Now()
	return b.storer.Update(ctx, rec)
}

// ComputeBackoff returns the wait before the next attempt: 20s, 80s, about 5m, then
// 20m. It covers a transcription server that is restarting or loading its model.
func ComputeBackoff(attempts int) time.Duration {
	const maxBackoff = 20 * time.Minute
	d := 5 * time.Second * time.Duration(math.Pow(4, float64(attempts)))
	return min(d, maxBackoff)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
