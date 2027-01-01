package embeddingbus

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/business/sdk/sqldb"
	"github.com/casebrophy/planner/foundation/embed"
	"github.com/casebrophy/planner/foundation/logger"
)

// Storer defines the persistence interface for embeddings.
type Storer interface {
	// Upsert stores an embedding, replacing what its source had before.
	Upsert(ctx context.Context, emb NewEmbedding) (Embedding, error)
	SearchByVector(ctx context.Context, vec []float32, sourceTypes []string, limit int) ([]SearchResult, error)
	DeleteBySource(ctx context.Context, sourceType string, sourceID uuid.UUID) error
	ExistsBySource(ctx context.Context, sourceType string, sourceID uuid.UUID) (bool, error)
	QueryNextStale(ctx context.Context, skip []uuid.UUID) (Source, error)
}

// Business manages embedding operations.
type Business struct {
	log      *logger.Logger
	storer   Storer
	embedder embed.Embedder

	mu       sync.Mutex
	failures map[uuid.UUID]failure
}

// failure records a source that could not be embedded, so IndexNext leaves it
// alone for a while and gets on with the others.
type failure struct {
	attempts      int
	nextAttemptAt time.Time
}

// NewBusiness creates a new Business.
func NewBusiness(log *logger.Logger, storer Storer, embedder embed.Embedder) *Business {
	return &Business{
		log:      log,
		storer:   storer,
		embedder: embedder,
		failures: make(map[uuid.UUID]failure),
	}
}

// Enabled reports whether an embedder is configured.
func (b *Business) Enabled() bool {
	return b.embedder != nil
}

// EmbedAndStore generates an embedding for the content and stores it, replacing
// what the source had before.
func (b *Business) EmbedAndStore(ctx context.Context, sourceType string, sourceID uuid.UUID, content string) error {
	if b.embedder == nil {
		return nil
	}

	vecs, err := b.embedder.Embed(ctx, []string{content})
	if err != nil {
		b.log.Info(ctx, "embeddingbus.embedandstore.embed", "source_type", sourceType, "source_id", sourceID, "ERROR", err)
		return fmt.Errorf("embed: %w", err)
	}
	if len(vecs) == 0 {
		return fmt.Errorf("embedder returned no vectors")
	}

	_, err = b.storer.Upsert(ctx, NewEmbedding{
		SourceType: sourceType,
		SourceID:   sourceID,
		Content:    content,
		Vector:     vecs[0],
	})
	if err != nil {
		b.log.Info(ctx, "embeddingbus.embedandstore.upsert", "source_type", sourceType, "source_id", sourceID, "ERROR", err)
		return fmt.Errorf("upsert: %w", err)
	}

	return nil
}

// DeleteBySource removes embeddings for a given source entity.
func (b *Business) DeleteBySource(ctx context.Context, sourceType string, sourceID uuid.UUID) error {
	return b.storer.DeleteBySource(ctx, sourceType, sourceID)
}

// IndexNext embeds one task or note whose current text is missing from the index
// or differs from what is stored. It returns false when there is none. A source
// that fails is returned as an error and skipped until its backoff has passed.
func (b *Business) IndexNext(ctx context.Context) (bool, error) {
	if b.embedder == nil {
		return false, nil
	}

	src, err := b.storer.QueryNextStale(ctx, b.deferred())
	if err != nil {
		if errors.Is(err, sqldb.ErrDBNotFound) {
			return false, nil
		}
		return false, fmt.Errorf("query next stale: %w", err)
	}

	if err := b.EmbedAndStore(ctx, src.Type, src.ID, src.Content); err != nil {
		// A shutdown is not the source's fault.
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		b.recordFailure(src.ID)
		return false, fmt.Errorf("index %s[%s]: %w", src.Type, src.ID, err)
	}

	b.mu.Lock()
	delete(b.failures, src.ID)
	b.mu.Unlock()

	return true, nil
}

func (b *Business) deferred() []uuid.UUID {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	var ids []uuid.UUID
	for id, f := range b.failures {
		if now.Before(f.nextAttemptAt) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (b *Business) recordFailure(id uuid.UUID) {
	b.mu.Lock()
	defer b.mu.Unlock()

	f := b.failures[id]
	f.attempts++
	f.nextAttemptAt = time.Now().Add(ComputeBackoff(f.attempts))
	b.failures[id] = f
}

// ComputeBackoff returns the wait before embedding a failed source again: 1m, 4m,
// 16m, then every hour.
func ComputeBackoff(attempts int) time.Duration {
	const maxBackoff = time.Hour
	d := 15 * time.Second * time.Duration(math.Pow(4, float64(min(attempts, 10))))
	return min(d, maxBackoff)
}

// EmbedQuery returns the vector for a search query.
func (b *Business) EmbedQuery(ctx context.Context, query string) ([]float32, error) {
	if b.embedder == nil {
		return nil, fmt.Errorf("no embedder configured")
	}

	vecs, err := b.embedder.Embed(ctx, []string{query})
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}
	if len(vecs) == 0 {
		return nil, fmt.Errorf("embedder returned no vectors")
	}

	return vecs[0], nil
}

// Search embeds the query text and returns semantically similar results.
func (b *Business) Search(ctx context.Context, query string, sourceTypes []string, limit int) ([]SearchResult, error) {
	vec, err := b.EmbedQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	results, err := b.storer.SearchByVector(ctx, vec, sourceTypes, limit)
	if err != nil {
		return nil, fmt.Errorf("searchbyvector: %w", err)
	}

	return results, nil
}
