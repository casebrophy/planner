package rawinputapp

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/casebrophy/planner/app/sdk/errs"
	"github.com/casebrophy/planner/app/sdk/query"
	"github.com/casebrophy/planner/business/domain/embeddingbus"
	"github.com/casebrophy/planner/business/domain/notebus"
	"github.com/casebrophy/planner/business/domain/rawinputbus"
	"github.com/casebrophy/planner/business/domain/taskbus"
	"github.com/casebrophy/planner/business/sdk/page"
	"github.com/casebrophy/planner/business/sdk/sqldb"
	"github.com/casebrophy/planner/business/types/rawinputsource"
	"github.com/casebrophy/planner/business/types/rawinputstatus"
	"github.com/casebrophy/planner/foundation/logger"
	"github.com/casebrophy/planner/foundation/web"
)

type app struct {
	log          *logger.Logger
	db           *sqlx.DB
	rawInputBus  *rawinputbus.Business
	taskBus      *taskbus.Business
	noteBus      *notebus.Business
	embeddingBus *embeddingbus.Business
}

func (a *app) queryAll(ctx context.Context, r *http.Request) web.Encoder {
	pg, err := page.Parse(r.URL.Query().Get("page"), r.URL.Query().Get("rows"))
	if err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	filter, err := parseFilter(r)
	if err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	orderBy, err := parseOrder(r)
	if err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	ris, err := a.rawInputBus.Query(ctx, filter, orderBy, pg)
	if err != nil {
		return errs.Newf(errs.Internal, "query: %s", err)
	}

	total, err := a.rawInputBus.Count(ctx, filter)
	if err != nil {
		return errs.Newf(errs.Internal, "count: %s", err)
	}

	return query.NewResult(toAppRawInputs(ris), total, pg.Number(), pg.RowsPerPage())
}

func (a *app) queryByID(ctx context.Context, r *http.Request) web.Encoder {
	id, err := uuid.Parse(web.Param(r, "raw_input_id"))
	if err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	ri, err := a.rawInputBus.QueryByID(ctx, id)
	if err != nil {
		if errors.Is(err, sqldb.ErrDBNotFound) {
			return errs.New(errs.NotFound, err)
		}
		return errs.Newf(errs.Internal, "query by id: %s", err)
	}

	return toAppRawInput(ri)
}

func (a *app) reprocess(ctx context.Context, r *http.Request) web.Encoder {
	id, err := uuid.Parse(web.Param(r, "raw_input_id"))
	if err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	ri, err := a.rawInputBus.ResetForReprocess(ctx, id)
	if err != nil {
		if errors.Is(err, sqldb.ErrDBNotFound) {
			return errs.New(errs.NotFound, err)
		}
		// Check if error is from the reprocess guard (invalid state)
		if strings.Contains(err.Error(), "cannot reprocess item with status") {
			return errs.New(errs.InvalidArgument, err)
		}
		return errs.Newf(errs.Internal, "reset for reprocess: %s", err)
	}

	return toAppRawInput(ri)
}

// capture puts typed text in the inbox.
func (a *app) capture(ctx context.Context, r *http.Request) web.Encoder {
	var input NewCapture
	if err := web.Decode(r, &input); err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	content := strings.TrimSpace(input.Content)
	if content == "" {
		return errs.Newf(errs.InvalidArgument, "content is required")
	}

	inbox := rawinputstatus.Inbox
	ri, err := a.rawInputBus.Create(ctx, rawinputbus.NewRawInput{
		SourceType: rawinputsource.Manual,
		RawContent: content,
		Status:     &inbox,
	})
	if err != nil {
		return errs.Newf(errs.Internal, "create: %s", err)
	}

	return toAppRawInput(ri)
}

// file turns an inbox item into a task or a note. The entity and the inbox change
// are written together, so a capture is never lost or filed twice.
func (a *app) file(ctx context.Context, r *http.Request) web.Encoder {
	id, err := uuid.Parse(web.Param(r, "raw_input_id"))
	if err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	var input FileRequest
	if err := web.Decode(r, &input); err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	ri, err := a.rawInputBus.QueryByID(ctx, id)
	if err != nil {
		if errors.Is(err, sqldb.ErrDBNotFound) {
			return errs.New(errs.NotFound, err)
		}
		return errs.Newf(errs.Internal, "query by id: %s", err)
	}

	tx, err := a.db.BeginTxx(ctx, nil)
	if err != nil {
		return errs.Newf(errs.Internal, "begin tx: %s", err)
	}
	defer func() { _ = tx.Rollback() }()

	var entityID uuid.UUID
	var entityText string

	switch input.Kind {
	case "task":
		task, err := toBusTask(input, ri.ID)
		if err != nil {
			return errs.New(errs.InvalidArgument, err)
		}
		if err := a.taskBus.CreateWithTx(ctx, tx, task); err != nil {
			return errs.Newf(errs.Internal, "create task: %s", err)
		}
		entityID = task.ID
		entityText = strings.TrimSpace(task.Title + "\n" + task.Description)

	case "note":
		note := toBusNote(input, ri)
		if err := a.noteBus.CreateWithTx(ctx, tx, note); err != nil {
			return errs.Newf(errs.Internal, "create note: %s", err)
		}
		entityID = note.ID
		entityText = note.Content

	default:
		return errs.Newf(errs.InvalidArgument, "invalid kind %q", input.Kind)
	}

	filed, err := a.rawInputBus.FileWithTx(ctx, tx, ri.ID, entityID, input.Kind, input.Keep)
	if err != nil {
		if errors.Is(err, sqldb.ErrDBNotFound) {
			return errs.Newf(errs.NotFound, "item is not in the inbox")
		}
		return errs.Newf(errs.Internal, "file: %s", err)
	}

	if err := tx.Commit(); err != nil {
		return errs.Newf(errs.Internal, "commit: %s", err)
	}

	if a.embeddingBus != nil {
		go func(kind string, id uuid.UUID, content string) {
			if err := a.embeddingBus.EmbedAndStore(context.Background(), kind, id, content); err != nil {
				a.log.Error(context.Background(), "rawinputapp.file.embed", "kind", kind, "id", id, "error", err)
			}
		}(input.Kind, entityID, entityText)
	}

	return FileResult{Kind: input.Kind, ID: entityID.String(), RawInput: toAppRawInput(filed)}
}

func (a *app) discard(ctx context.Context, r *http.Request) web.Encoder {
	return a.move(ctx, r, a.rawInputBus.Discard)
}

func (a *app) restore(ctx context.Context, r *http.Request) web.Encoder {
	return a.move(ctx, r, a.rawInputBus.Restore)
}

func (a *app) move(ctx context.Context, r *http.Request, fn func(context.Context, uuid.UUID) (rawinputbus.RawInput, error)) web.Encoder {
	id, err := uuid.Parse(web.Param(r, "raw_input_id"))
	if err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	ri, err := fn(ctx, id)
	if err != nil {
		if errors.Is(err, sqldb.ErrDBNotFound) {
			return errs.New(errs.NotFound, err)
		}
		return errs.Newf(errs.Internal, "move: %s", err)
	}

	return toAppRawInput(ri)
}
