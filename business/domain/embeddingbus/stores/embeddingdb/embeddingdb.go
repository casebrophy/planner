package embeddingdb

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/pgvector/pgvector-go"

	"github.com/casebrophy/planner/business/domain/embeddingbus"
	"github.com/casebrophy/planner/business/sdk/sqldb"
	"github.com/casebrophy/planner/foundation/logger"
)

// Store implements embeddingbus.Storer using pgvector.
type Store struct {
	log *logger.Logger
	db  *sqlx.DB
}

// NewStore creates a new Store.
func NewStore(log *logger.Logger, db *sqlx.DB) *Store {
	return &Store{log: log, db: db}
}

// Upsert stores an embedding, replacing the one its source had. It is a single
// statement, so the source is never left with none or with two.
func (s *Store) Upsert(ctx context.Context, emb embeddingbus.NewEmbedding) (embeddingbus.Embedding, error) {
	dbEmb := toDBEmbedding(emb)

	const q = `
	INSERT INTO embeddings
		(embedding_id, source_type, source_id, content, embedding, created_at, updated_at)
	VALUES
		(:embedding_id, :source_type, :source_id, :content, :embedding, :created_at, :updated_at)
	ON CONFLICT (source_type, source_id) DO UPDATE SET
		content = EXCLUDED.content,
		embedding = EXCLUDED.embedding,
		updated_at = EXCLUDED.updated_at`

	if err := sqldb.NamedExecContext(ctx, s.log, s.db, q, dbEmb); err != nil {
		return embeddingbus.Embedding{}, fmt.Errorf("namedexeccontext: %w", err)
	}

	return toBusEmbedding(dbEmb), nil
}

// notDeleted leaves out embeddings whose task, note or event no longer exists.
const notDeleted = `
	NOT (source_type = 'task' AND NOT EXISTS (SELECT 1 FROM tasks WHERE task_id = source_id))
	AND NOT (source_type = 'note' AND NOT EXISTS (SELECT 1 FROM notes WHERE note_id = source_id))
	AND NOT (source_type = 'event' AND NOT EXISTS (SELECT 1 FROM events WHERE event_id = source_id))`

// SearchByVector finds the nearest embeddings by cosine similarity.
func (s *Store) SearchByVector(ctx context.Context, vec []float32, sourceTypes []string, limit int) ([]embeddingbus.SearchResult, error) {
	if limit <= 0 {
		limit = 10
	}

	pgVec := pgvector.NewVector(vec)

	var rows []searchResultDB
	var err error

	if len(sourceTypes) > 0 {
		q := `
		SELECT embedding_id, source_type, source_id, content, embedding, created_at, updated_at,
		       1 - (embedding <=> $1) AS similarity
		FROM embeddings
		WHERE source_type = ANY($2) AND ` + notDeleted + `
		ORDER BY embedding <=> $1
		LIMIT $3`
		err = s.db.SelectContext(ctx, &rows, q, pgVec, pq.Array(sourceTypes), limit)
	} else {
		q := `
		SELECT embedding_id, source_type, source_id, content, embedding, created_at, updated_at,
		       1 - (embedding <=> $1) AS similarity
		FROM embeddings
		WHERE ` + notDeleted + `
		ORDER BY embedding <=> $1
		LIMIT $2`
		err = s.db.SelectContext(ctx, &rows, q, pgVec, limit)
	}

	if err != nil {
		return nil, fmt.Errorf("selectcontext: %w", err)
	}

	results := make([]embeddingbus.SearchResult, len(rows))
	for i, r := range rows {
		results[i] = toBusSearchResult(r)
	}

	return results, nil
}

// DeleteBySource removes all embeddings for a given source entity.
func (s *Store) DeleteBySource(ctx context.Context, sourceType string, sourceID uuid.UUID) error {
	data := struct {
		SourceType string    `db:"source_type"`
		SourceID   uuid.UUID `db:"source_id"`
	}{
		SourceType: sourceType,
		SourceID:   sourceID,
	}

	const q = `DELETE FROM embeddings WHERE source_type = :source_type AND source_id = :source_id`

	if err := sqldb.NamedExecContext(ctx, s.log, s.db, q, data); err != nil {
		return fmt.Errorf("namedexeccontext: %w", err)
	}

	return nil
}

// ExistsBySource checks if an embedding exists for a given source entity.
func (s *Store) ExistsBySource(ctx context.Context, sourceType string, sourceID uuid.UUID) (bool, error) {
	var exists bool
	q := `SELECT COALESCE((SELECT 1 FROM embeddings WHERE source_type = $1 AND source_id = $2 LIMIT 1), 0) > 0`
	if err := s.db.GetContext(ctx, &exists, q, sourceType, sourceID); err != nil {
		return false, fmt.Errorf("getcontext: %w", err)
	}
	return exists, nil
}

// QueryNextStale returns the most recently changed task or note whose text has no
// embedding or a different one. The task text matches embeddingbus.TaskContent.
func (s *Store) QueryNextStale(ctx context.Context, skip []uuid.UUID) (embeddingbus.Source, error) {
	ids := make([]string, len(skip))
	for i, id := range skip {
		ids[i] = id.String()
	}

	data := struct {
		Skip any `db:"skip"`
	}{
		Skip: pq.Array(ids),
	}

	const q = `
	SELECT source_type, source_id, content
	FROM (
		SELECT 'task' AS source_type, task_id AS source_id, updated_at,
		       CASE WHEN description = '' THEN title ELSE title || E'\n' || description END AS content
		FROM tasks
		UNION ALL
		SELECT 'note', note_id, updated_at, content
		FROM notes
	) AS s
	WHERE content <> ''
		AND source_id <> ALL(CAST(:skip AS uuid[]))
		AND NOT EXISTS (
			SELECT 1 FROM embeddings e
			WHERE e.source_type = s.source_type AND e.source_id = s.source_id AND e.content = s.content
		)
	ORDER BY updated_at DESC
	LIMIT 1`

	var dbSrc sourceDB
	if err := sqldb.NamedQueryStruct(ctx, s.log, s.db, q, data, &dbSrc); err != nil {
		return embeddingbus.Source{}, fmt.Errorf("namedquerystruct: %w", err)
	}

	return toBusSource(dbSrc), nil
}
