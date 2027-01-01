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
	"github.com/casebrophy/planner/business/domain/recordingbus"
	"github.com/casebrophy/planner/business/domain/suggestionbus"
	"github.com/casebrophy/planner/business/domain/taskbus"
	"github.com/casebrophy/planner/business/sdk/page"
	"github.com/casebrophy/planner/business/sdk/sqldb"
	"github.com/casebrophy/planner/business/types/rawinputsource"
	"github.com/casebrophy/planner/business/types/rawinputstatus"
	"github.com/casebrophy/planner/business/types/suggestionstatus"
	"github.com/casebrophy/planner/foundation/logger"
	"github.com/casebrophy/planner/foundation/web"
)

type app struct {
	log           *logger.Logger
	db            *sqlx.DB
	rawInputBus   *rawinputbus.Business
	taskBus       *taskbus.Business
	noteBus       *notebus.Business
	recordingBus  *recordingbus.Business
	embeddingBus  *embeddingbus.Business
	suggestionBus *suggestionbus.Business // nil when suggestions are off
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

	items, err := a.toAppItems(ctx, ris)
	if err != nil {
		return errs.Newf(errs.Internal, "convert: %s", err)
	}

	return query.NewResult(items, total, pg.Number(), pg.RowsPerPage())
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

	return a.respond(ctx, ri)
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

	return a.respond(ctx, ri)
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

	return a.respond(ctx, ri)
}

// update corrects the text of an item that is still in the inbox.
func (a *app) update(ctx context.Context, r *http.Request) web.Encoder {
	var input UpdateCapture
	if err := web.Decode(r, &input); err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	content := strings.TrimSpace(input.Content)
	if content == "" {
		return errs.Newf(errs.InvalidArgument, "content is required")
	}

	return a.move(ctx, r, func(ctx context.Context, id uuid.UUID) (rawinputbus.RawInput, error) {
		return a.rawInputBus.UpdateContent(ctx, id, content)
	})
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

	created, filed, errResp := a.fileItems(ctx, ri, []FileRequest{input}, input.Keep)
	if errResp != nil {
		return errResp
	}

	// What stays behind has to be read again without the part that was just filed.
	if input.Keep && a.suggestionBus != nil {
		if err := a.suggestionBus.Reset(ctx, ri.ID); err != nil {
			a.log.Error(ctx, "rawinputapp.file.reset", "id", ri.ID, "error", err)
		}
	}

	items, err := a.toAppItems(ctx, []rawinputbus.RawInput{filed})
	if err != nil {
		return errs.Newf(errs.Internal, "convert: %s", err)
	}

	return FileResult{Kind: created[0].Kind, ID: created[0].ID, RawInput: items[0]}
}

// accept turns an inbox item into every task and note in the request, or into none.
func (a *app) accept(ctx context.Context, r *http.Request) web.Encoder {
	id, err := uuid.Parse(web.Param(r, "raw_input_id"))
	if err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	var input AcceptRequest
	if err := web.Decode(r, &input); err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	if len(input.Items) == 0 {
		return errs.Newf(errs.InvalidArgument, "items is required")
	}

	ri, err := a.rawInputBus.QueryByID(ctx, id)
	if err != nil {
		if errors.Is(err, sqldb.ErrDBNotFound) {
			return errs.New(errs.NotFound, err)
		}
		return errs.Newf(errs.Internal, "query by id: %s", err)
	}

	created, filed, errResp := a.fileItems(ctx, ri, input.Items, false)
	if errResp != nil {
		return errResp
	}

	items, err := a.toAppItems(ctx, []rawinputbus.RawInput{filed})
	if err != nil {
		return errs.Newf(errs.Internal, "convert: %s", err)
	}

	return AcceptResult{Items: created, RawInput: items[0]}
}

// fileItems creates the tasks and notes and moves the inbox item in one transaction.
// The item remembers the first of them as what it became.
func (a *app) fileItems(ctx context.Context, ri rawinputbus.RawInput, inputs []FileRequest, keep bool) ([]FiledItem, rawinputbus.RawInput, *errs.Error) {
	tx, err := a.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, rawinputbus.RawInput{}, errs.Newf(errs.Internal, "begin tx: %s", err)
	}
	defer func() { _ = tx.Rollback() }()

	ids := make([]uuid.UUID, len(inputs))
	texts := make([]string, len(inputs))

	for i, input := range inputs {
		switch input.Kind {
		case "task":
			task, err := toBusTask(input, ri.ID)
			if err != nil {
				return nil, rawinputbus.RawInput{}, errs.New(errs.InvalidArgument, err)
			}
			if err := a.taskBus.CreateWithTx(ctx, tx, task); err != nil {
				return nil, rawinputbus.RawInput{}, errs.Newf(errs.Internal, "create task: %s", err)
			}
			ids[i] = task.ID
			texts[i] = strings.TrimSpace(task.Title + "\n" + task.Description)

		case "note":
			note := toBusNote(input, ri)
			if note.Content == "" {
				return nil, rawinputbus.RawInput{}, errs.Newf(errs.InvalidArgument, "content is required")
			}
			if err := a.noteBus.CreateWithTx(ctx, tx, note); err != nil {
				return nil, rawinputbus.RawInput{}, errs.Newf(errs.Internal, "create note: %s", err)
			}
			ids[i] = note.ID
			texts[i] = note.Content

		default:
			return nil, rawinputbus.RawInput{}, errs.Newf(errs.InvalidArgument, "invalid kind %q", input.Kind)
		}
	}

	filed, err := a.rawInputBus.FileWithTx(ctx, tx, ri.ID, ids[0], inputs[0].Kind, keep)
	if err != nil {
		if errors.Is(err, sqldb.ErrDBNotFound) {
			return nil, rawinputbus.RawInput{}, errs.Newf(errs.NotFound, "item is not in the inbox")
		}
		return nil, rawinputbus.RawInput{}, errs.Newf(errs.Internal, "file: %s", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, rawinputbus.RawInput{}, errs.Newf(errs.Internal, "commit: %s", err)
	}

	created := make([]FiledItem, len(inputs))
	for i, input := range inputs {
		created[i] = FiledItem{Kind: input.Kind, ID: ids[i].String()}
	}

	if a.embeddingBus != nil {
		go func() {
			for i, input := range inputs {
				if err := a.embeddingBus.EmbedAndStore(context.Background(), input.Kind, ids[i], texts[i]); err != nil {
					a.log.Error(context.Background(), "rawinputapp.file.embed", "kind", input.Kind, "id", ids[i], "error", err)
				}
			}
		}()
	}

	return created, filed, nil
}

// suggest has an item read again.
func (a *app) suggest(ctx context.Context, r *http.Request) web.Encoder {
	if a.suggestionBus == nil {
		return errs.Newf(errs.InvalidArgument, "suggestions are not set up on this server")
	}

	return a.move(ctx, r, func(ctx context.Context, id uuid.UUID) (rawinputbus.RawInput, error) {
		if err := a.suggestionBus.Reset(ctx, id); err != nil {
			return rawinputbus.RawInput{}, err
		}
		return a.rawInputBus.QueryByID(ctx, id)
	})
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

	return a.respond(ctx, ri)
}

// toAppItems converts raw inputs and attaches the recording each one came from and
// what it might become.
func (a *app) toAppItems(ctx context.Context, ris []rawinputbus.RawInput) ([]RawInput, error) {
	ids := make([]uuid.UUID, len(ris))
	for i, ri := range ris {
		ids[i] = ri.ID
	}

	recs, err := a.recordingBus.QueryByRawInputIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	byRawInput := make(map[uuid.UUID]recordingbus.Recording, len(recs))
	for _, rec := range recs {
		byRawInput[rec.RawInputID] = rec
	}

	items := toAppRawInputs(ris)
	for i, ri := range ris {
		if rec, ok := byRawInput[ri.ID]; ok {
			items[i].Recording = toAppRecording(rec)
		}
	}

	if a.suggestionBus == nil {
		return items, nil
	}

	sgs, err := a.suggestionBus.QueryByRawInputIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	suggestions := make(map[uuid.UUID]suggestionbus.Suggestion, len(sgs))
	for _, sg := range sgs {
		suggestions[sg.RawInputID] = sg
	}

	for i, ri := range ris {
		if ri.Status != rawinputstatus.Inbox || ri.RawContent == "" {
			continue
		}
		// An item that hasn't been read, or was edited since, is about to be.
		sg, ok := suggestions[ri.ID]
		if !ok || sg.SourceText != ri.RawContent {
			sg = suggestionbus.Suggestion{Status: suggestionstatus.Pending}
		}
		items[i].Suggestion = toAppSuggestion(sg)
	}

	return items, nil
}

func (a *app) respond(ctx context.Context, ri rawinputbus.RawInput) web.Encoder {
	items, err := a.toAppItems(ctx, []rawinputbus.RawInput{ri})
	if err != nil {
		return errs.Newf(errs.Internal, "convert: %s", err)
	}

	return items[0]
}
