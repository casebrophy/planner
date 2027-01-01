package embeddingbus

import (
	"time"

	"github.com/google/uuid"
)

// Embedding represents a stored vector embedding.
type Embedding struct {
	ID         uuid.UUID
	SourceType string
	SourceID   uuid.UUID
	Content    string
	Vector     []float32
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// NewEmbedding contains the fields needed to create a new embedding.
type NewEmbedding struct {
	SourceType string
	SourceID   uuid.UUID
	Content    string
	Vector     []float32
}

// Source is a task or note whose current text is not in the index yet.
type Source struct {
	Type    string
	ID      uuid.UUID
	Content string
}

// SearchResult is an embedding with its similarity score.
type SearchResult struct {
	Embedding
	Similarity float64
}
