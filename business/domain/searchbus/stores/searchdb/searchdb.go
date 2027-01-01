// Package searchdb searches the tasks, notes and embeddings tables.
package searchdb

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/pgvector/pgvector-go"

	"github.com/casebrophy/planner/business/domain/searchbus"
	"github.com/casebrophy/planner/business/sdk/sqldb"
	"github.com/casebrophy/planner/foundation/logger"
)

type Store struct {
	log *logger.Logger
	db  *sqlx.DB
}

func NewStore(log *logger.Logger, db *sqlx.DB) *Store {
	return &Store{log: log, db: db}
}

// items presents tasks and notes, archived ones included, with the same columns.
const items = `
	WITH items AS (
		SELECT 'task' AS kind, task_id AS id, title, description AS content, status,
		       archived_at IS NOT NULL AS archived, created_at, updated_at, due_date, completed_at
		FROM tasks
		UNION ALL
		SELECT 'note', note_id, '', content, '',
		       archived_at IS NOT NULL, created_at, updated_at, NULL, NULL
		FROM notes
	)`

// QueryNearest joins from the items, so an embedding whose task or note has been
// deleted is never returned. Every row is compared, which is exact and quick at
// the size of one person's notes.
func (s *Store) QueryNearest(ctx context.Context, vec []float32, minSimilarity float64, limit int) ([]searchbus.Item, error) {
	data := map[string]any{
		"vector":         pgvector.NewVector(vec),
		"min_similarity": minSimilarity,
		"rows":           limit,
	}

	const q = items + `
	SELECT * FROM (
		SELECT i.*, 1 - (e.embedding <=> :vector) AS similarity
		FROM items i
		JOIN embeddings e ON e.source_type = i.kind AND e.source_id = i.id
	) AS scored
	WHERE similarity >= :min_similarity
	ORDER BY similarity DESC, updated_at DESC
	LIMIT :rows`

	dbItems, err := sqldb.NamedQuerySlice[itemDB](ctx, s.log, s.db, q, data)
	if err != nil {
		return nil, fmt.Errorf("namedqueryslice: %w", err)
	}

	return toBusItems(dbItems), nil
}

// QueryByKeywords returns items holding any of the words at the start of a word,
// those holding more of them first. The words must hold only letters and digits.
func (s *Store) QueryByKeywords(ctx context.Context, words []string, limit int) ([]searchbus.Item, error) {
	data := map[string]any{
		"words": pq.Array(words),
		"rows":  limit,
	}

	const q = items + `
	SELECT i.*, 0 AS similarity
	FROM items i
	CROSS JOIN LATERAL (
		SELECT COUNT(*) AS hits
		FROM unnest(CAST(:words AS text[])) AS w
		WHERE i.title || ' ' || i.content ~* ('\m' || w)
	) AS m
	WHERE m.hits > 0
	ORDER BY m.hits DESC, i.updated_at DESC
	LIMIT :rows`

	dbItems, err := sqldb.NamedQuerySlice[itemDB](ctx, s.log, s.db, q, data)
	if err != nil {
		return nil, fmt.Errorf("namedqueryslice: %w", err)
	}

	return toBusItems(dbItems), nil
}
