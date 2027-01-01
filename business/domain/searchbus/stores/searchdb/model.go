package searchdb

import (
	"database/sql"
	"time"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/business/domain/searchbus"
)

type itemDB struct {
	Kind        string       `db:"kind"`
	ID          uuid.UUID    `db:"id"`
	Title       string       `db:"title"`
	Content     string       `db:"content"`
	Status      string       `db:"status"`
	Archived    bool         `db:"archived"`
	CreatedAt   time.Time    `db:"created_at"`
	UpdatedAt   time.Time    `db:"updated_at"`
	DueDate     sql.NullTime `db:"due_date"`
	CompletedAt sql.NullTime `db:"completed_at"`
	Similarity  float64      `db:"similarity"`
}

func toBusItem(db itemDB) searchbus.Item {
	item := searchbus.Item{
		Kind:       db.Kind,
		ID:         db.ID,
		Title:      db.Title,
		Content:    db.Content,
		Status:     db.Status,
		Archived:   db.Archived,
		CreatedAt:  db.CreatedAt,
		UpdatedAt:  db.UpdatedAt,
		Similarity: db.Similarity,
	}
	if db.DueDate.Valid {
		item.DueDate = &db.DueDate.Time
	}
	if db.CompletedAt.Valid {
		item.CompletedAt = &db.CompletedAt.Time
	}
	return item
}

func toBusItems(dbs []itemDB) []searchbus.Item {
	items := make([]searchbus.Item, len(dbs))
	for i, db := range dbs {
		items[i] = toBusItem(db)
	}
	return items
}
