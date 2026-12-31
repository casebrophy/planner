package recordingdb

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/casebrophy/planner/business/domain/recordingbus"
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

func (s *Store) CreateWithTx(ctx context.Context, tx sqlx.ExtContext, rec recordingbus.Recording) error {
	const q = `
	INSERT INTO recordings
		(recording_id, raw_input_id, content_type, size_bytes, duration_ms, status, transcript, error, attempts, next_attempt_at, created_at, updated_at)
	VALUES
		(:recording_id, :raw_input_id, :content_type, :size_bytes, :duration_ms, :status, :transcript, :error, :attempts, :next_attempt_at, :created_at, :updated_at)`

	if err := sqldb.NamedExecContext(ctx, s.log, tx, q, toDBRecording(rec)); err != nil {
		return fmt.Errorf("namedexeccontext: %w", err)
	}

	return nil
}

func (s *Store) Update(ctx context.Context, rec recordingbus.Recording) error {
	const q = `
	UPDATE recordings SET
		duration_ms = :duration_ms,
		status = :status,
		error = :error,
		attempts = :attempts,
		next_attempt_at = :next_attempt_at,
		updated_at = :updated_at
	WHERE
		recording_id = :recording_id`

	if err := sqldb.NamedExecContext(ctx, s.log, s.db, q, toDBRecording(rec)); err != nil {
		return fmt.Errorf("namedexeccontext: %w", err)
	}

	return nil
}

// Complete stores the transcript and gives it to the inbox item in one statement. The
// item's text is only replaced when it is empty or still the previous transcript, so
// a correction is never overwritten.
func (s *Store) Complete(ctx context.Context, rec recordingbus.Recording) error {
	const q = `
	WITH previous AS (
		SELECT transcript FROM recordings WHERE recording_id = :recording_id
	), done AS (
		UPDATE recordings SET
			duration_ms = :duration_ms,
			status = :status,
			transcript = :transcript,
			error = NULL,
			next_attempt_at = NULL,
			updated_at = :updated_at
		WHERE
			recording_id = :recording_id
	)
	UPDATE raw_inputs
	SET raw_content = :transcript
	WHERE raw_input_id = :raw_input_id
	  AND (raw_content = '' OR raw_content = (SELECT transcript FROM previous))`

	if err := sqldb.NamedExecContext(ctx, s.log, s.db, q, toDBRecording(rec)); err != nil {
		return fmt.Errorf("namedexeccontext: %w", err)
	}

	return nil
}

func (s *Store) QueryByID(ctx context.Context, id uuid.UUID) (recordingbus.Recording, error) {
	data := struct {
		ID uuid.UUID `db:"recording_id"`
	}{
		ID: id,
	}

	const q = `SELECT recording_id, raw_input_id, content_type, size_bytes, duration_ms, status, transcript, error, attempts, next_attempt_at, created_at, updated_at FROM recordings WHERE recording_id = :recording_id`

	var rec recordingDB
	if err := sqldb.NamedQueryStruct(ctx, s.log, s.db, q, data, &rec); err != nil {
		return recordingbus.Recording{}, fmt.Errorf("namedquerystruct: %w", err)
	}

	return toBusRecording(rec), nil
}

func (s *Store) QueryByRawInputIDs(ctx context.Context, ids []uuid.UUID) ([]recordingbus.Recording, error) {
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = id.String()
	}
	data := map[string]any{
		"raw_input_ids": keys,
	}

	const q = `SELECT recording_id, raw_input_id, content_type, size_bytes, duration_ms, status, transcript, error, attempts, next_attempt_at, created_at, updated_at FROM recordings WHERE raw_input_id = ANY(CAST(:raw_input_ids AS UUID[]))`

	recs, err := sqldb.NamedQuerySlice[recordingDB](ctx, s.log, s.db, q, data)
	if err != nil {
		return nil, fmt.Errorf("namedqueryslice: %w", err)
	}

	return toBusRecordings(recs), nil
}

func (s *Store) QueryNextPending(ctx context.Context) (recordingbus.Recording, error) {
	const q = `
	SELECT recording_id, raw_input_id, content_type, size_bytes, duration_ms, status, transcript, error, attempts, next_attempt_at, created_at, updated_at
	FROM recordings
	WHERE status = 'pending'
	  AND (next_attempt_at IS NULL OR next_attempt_at <= NOW())
	ORDER BY created_at ASC
	FETCH NEXT 1 ROWS ONLY`

	var rec recordingDB
	if err := sqldb.NamedQueryStruct(ctx, s.log, s.db, q, map[string]any{}, &rec); err != nil {
		return recordingbus.Recording{}, fmt.Errorf("namedquerystruct: %w", err)
	}

	return toBusRecording(rec), nil
}
