package suggestiondb

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/casebrophy/planner/business/domain/suggestionbus"
	"github.com/casebrophy/planner/business/sdk/sqldb"
	"github.com/casebrophy/planner/foundation/logger"
)

type Store struct {
	log *logger.Logger
	db  sqlx.ExtContext
}

func NewStore(log *logger.Logger, db *sqlx.DB) *Store {
	return &Store{
		log: log,
		db:  db,
	}
}

// Save stores a suggestion, replacing the one the item had before.
func (s *Store) Save(ctx context.Context, sg suggestionbus.Suggestion) error {
	dbSg, err := toDBSuggestion(sg)
	if err != nil {
		return err
	}

	const q = `
	INSERT INTO suggestions
		(raw_input_id, status, source_text, items, attempts, next_attempt_at, created_at, updated_at)
	VALUES
		(:raw_input_id, :status, :source_text, :items, :attempts, :next_attempt_at, :created_at, :updated_at)
	ON CONFLICT (raw_input_id) DO UPDATE SET
		status = EXCLUDED.status,
		source_text = EXCLUDED.source_text,
		items = EXCLUDED.items,
		attempts = EXCLUDED.attempts,
		next_attempt_at = EXCLUDED.next_attempt_at,
		updated_at = EXCLUDED.updated_at`

	if err := sqldb.NamedExecContext(ctx, s.log, s.db, q, dbSg); err != nil {
		return fmt.Errorf("namedexeccontext: %w", err)
	}

	return nil
}

func (s *Store) Delete(ctx context.Context, rawInputID uuid.UUID) error {
	data := struct {
		ID uuid.UUID `db:"raw_input_id"`
	}{
		ID: rawInputID,
	}

	const q = `DELETE FROM suggestions WHERE raw_input_id = :raw_input_id`

	if err := sqldb.NamedExecContext(ctx, s.log, s.db, q, data); err != nil {
		return fmt.Errorf("namedexeccontext: %w", err)
	}

	return nil
}

func (s *Store) QueryByRawInputIDs(ctx context.Context, ids []uuid.UUID) ([]suggestionbus.Suggestion, error) {
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = id.String()
	}
	data := map[string]any{
		"raw_input_ids": keys,
	}

	const q = `SELECT raw_input_id, status, source_text, items, attempts, next_attempt_at, created_at, updated_at FROM suggestions WHERE raw_input_id = ANY(CAST(:raw_input_ids AS UUID[]))`

	rows, err := sqldb.NamedQuerySlice[suggestionDB](ctx, s.log, s.db, q, data)
	if err != nil {
		return nil, fmt.Errorf("namedqueryslice: %w", err)
	}

	sgs := make([]suggestionbus.Suggestion, len(rows))
	for i, row := range rows {
		sg, err := toBusSuggestion(row)
		if err != nil {
			return nil, err
		}
		sgs[i] = sg
	}

	return sgs, nil
}

// QueryNextUnread finds the newest inbox item whose current text hasn't been read, or
// whose next attempt is due. Attempts at an older text don't count.
func (s *Store) QueryNextUnread(ctx context.Context) (suggestionbus.Capture, error) {
	const q = `
	SELECT
		ri.raw_input_id,
		ri.raw_content,
		ri.created_at,
		CASE WHEN sg.source_text = ri.raw_content THEN sg.attempts ELSE 0 END AS attempts
	FROM raw_inputs ri
	LEFT JOIN suggestions sg ON sg.raw_input_id = ri.raw_input_id
	WHERE ri.status = 'inbox'
	  AND ri.raw_content <> ''
	  AND (
		sg.raw_input_id IS NULL
		OR sg.source_text <> ri.raw_content
		OR (sg.status = 'pending' AND sg.next_attempt_at <= NOW())
	  )
	ORDER BY ri.created_at DESC
	FETCH NEXT 1 ROWS ONLY`

	var capture captureDB
	if err := sqldb.NamedQueryStruct(ctx, s.log, s.db, q, map[string]any{}, &capture); err != nil {
		return suggestionbus.Capture{}, fmt.Errorf("namedquerystruct: %w", err)
	}

	return toBusCapture(capture), nil
}

func (s *Store) QueryOpenTasks(ctx context.Context, limit int) ([]suggestionbus.TaskRef, error) {
	data := map[string]any{
		"limit": limit,
	}

	const q = `
	SELECT task_id, title
	FROM tasks
	WHERE status IN ('open', 'blocked') AND archived_at IS NULL
	ORDER BY updated_at DESC
	FETCH NEXT :limit ROWS ONLY`

	rows, err := sqldb.NamedQuerySlice[taskRefDB](ctx, s.log, s.db, q, data)
	if err != nil {
		return nil, fmt.Errorf("namedqueryslice: %w", err)
	}

	tasks := make([]suggestionbus.TaskRef, len(rows))
	for i, row := range rows {
		tasks[i] = suggestionbus.TaskRef{ID: row.ID, Title: row.Title}
	}

	return tasks, nil
}

// QueryFiled returns the text of the tasks and notes already made from an item.
func (s *Store) QueryFiled(ctx context.Context, rawInputID uuid.UUID) ([]string, error) {
	data := struct {
		ID uuid.UUID `db:"raw_input_id"`
	}{
		ID: rawInputID,
	}

	const q = `
	SELECT TRIM(BOTH E' \n' FROM title || E'\n' || description) AS text FROM tasks WHERE raw_input_id = :raw_input_id
	UNION ALL
	SELECT content AS text FROM notes WHERE raw_input_id = :raw_input_id`

	rows, err := sqldb.NamedQuerySlice[filedDB](ctx, s.log, s.db, q, data)
	if err != nil {
		return nil, fmt.Errorf("namedqueryslice: %w", err)
	}

	texts := make([]string, len(rows))
	for i, row := range rows {
		texts[i] = row.Text
	}

	return texts, nil
}
