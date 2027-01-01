# Embedding Domain Architecture

**Domain:** `business/domain/embeddingbus`  
**Infrastructure:** `foundation/embed` (Embedder interface)  
**Store:** `business/domain/embeddingbus/stores/embeddingdb`  
**Database:** pgvector-enabled PostgreSQL (v1.29 migration)

---

## Overview

The embedding domain provides semantic search across all planner data. It generates vector embeddings from captured content (emails, tasks, notes, events, voice) and enables natural language queries via the `search_semantic` MCP tool.

**Three layers:**
- **Foundation** (`foundation/embed/`): Cross-domain Embedder interface
- **Business** (`embeddingbus`): Embedding operations and vector search
- **Store** (`embeddingdb`): pgvector SQL operations

**Sensitivity routing:** Embeddings of transaction data stay local (OllamaEmbedder). All other content can be embedded with any configured embedder.

---

## File Map

```
foundation/embed/
  ├── embed.go            # Embedder interface
  ├── embed_test.go       # Unit tests (httptest mocking)
  └── ollama.go           # OllamaEmbedder implementation
      └── ollama_test.go  # OllamaEmbedder tests

business/domain/embeddingbus/
  ├── model.go            # Embedding, NewEmbedding, Source, SearchResult
  ├── content.go          # TaskContent, EventContent: the text embedded for a source
  ├── embeddingbus.go     # Business struct, Storer interface, EmbedAndStore, IndexNext, EmbedQuery, Search
  ├── filter.go           # QueryFilter (source types, date range)
  ├── order.go            # OrderBy constants
  └── stores/
      └── embeddingdb/
          ├── model.go    # DB struct + conversions (toEmbedding, toDBEmbedding)
          ├── embeddingdb.go  # Storer implementation, pgvector SQL
          ├── filter.go   # applyFilter() → WHERE clauses
          └── order.go    # orderByFields map + orderByClause()
```

---

## Types

### Foundation Layer (`foundation/embed`)

```go
// Embedder generates vector embeddings from text.
type Embedder interface {
    Embed(ctx context.Context, texts []string) ([][]float32, error)
    Dimensions() int
}
```

### Business Layer (`embeddingbus`)

```go
// Embedding is a stored vector embedding.
type Embedding struct {
    ID         uuid.UUID
    SourceType string      // 'email', 'task', 'note', 'event', 'context', 'voice'
    SourceID   uuid.UUID
    Content    string      // the text that was embedded
    Vector     []float32   // 1024-dimensional vector
    CreatedAt  time.Time
    UpdatedAt  time.Time
}

// NewEmbedding is the input to create an embedding.
type NewEmbedding struct {
    SourceType string
    SourceID   uuid.UUID
    Content    string
    Vector     []float32
}

// SearchResult is an embedding with similarity score.
type SearchResult struct {
    Embedding
    Similarity float64  // cosine similarity [0, 1]
}

// QueryFilter narrows search by source and date.
type QueryFilter struct {
    SourceTypes []string
    CreatedAfter *time.Time
    CreatedBefore *time.Time
}
```

### Store Layer (`embeddingdb`)

```go
// DB struct mirrors the embeddings table.
type Embedding struct {
    ID         string      // UUID
    SourceType string
    SourceID   string      // UUID
    Content    string
    Embedding  pgvector.Vector  // pgvector-go type ([]float32 serialized)
    CreatedAt  time.Time
    UpdatedAt  time.Time
}

// Conversions
func toEmbedding(db Embedding) embeddingbus.Embedding
func toDBEmbedding(emb embeddingbus.NewEmbedding) Embedding
```

---

## Storer Interface

```go
type Storer interface {
    // Upsert replaces what the source had (unique on source_type, source_id).
    Upsert(ctx context.Context, emb NewEmbedding) (Embedding, error)
    SearchByVector(ctx context.Context, vec []float32, sourceTypes []string, limit int) ([]SearchResult, error)
    DeleteBySource(ctx context.Context, sourceType string, sourceID uuid.UUID) error
    ExistsBySource(ctx context.Context, sourceType string, sourceID uuid.UUID) (bool, error)
    // QueryNextStale returns a task or note with no embedding or an outdated one.
    QueryNextStale(ctx context.Context, skip []uuid.UUID) (Source, error)
}
```

---

## Business Methods

- `Enabled()`: an embedder is configured.
- `EmbedAndStore(ctx, type, id, content)`: embed and upsert. No-op without an embedder.
- `IndexNext(ctx) (bool, error)`: embed one stale task or note, newest first. A source that fails is returned as an error and skipped for `ComputeBackoff` (1m, 4m, 16m, then 1h; kept in memory, cleared on restart).
- `EmbedQuery(ctx, query)`: the vector for a query (used by searchbus).
- `Search(ctx, query, sourceTypes, limit)`: nearest embeddings, for MCP and ingestion.
- `DeleteBySource(ctx, type, id)`.

## Keeping the index current

- `api/services/planner/jobs/index.go` `IndexJob` calls `IndexNext` whenever an embedder is configured, whatever the Automation flag. It waits 10s when idle and doubles the wait after each error in a row, up to 5 minutes.
- It covers tasks and notes: created while Ollama was down, edited, or filed by any path. Events and emails are only embedded when written.
- Build the text with `TaskContent` or `EventContent` (notes use their content). `QueryNextStale` builds the task text again in SQL; the two must agree.
- Embeddings of deleted tasks, notes and events stay in the table but `SearchByVector` and searchdb leave them out.

---

## SQL Operations

- **Upsert:** `INSERT ... ON CONFLICT (source_type, source_id) DO UPDATE`.
- **SearchByVector:** cosine distance `<=>`, similarity is `1 - distance`.
- **Migration 1.51:** removes duplicate rows (newest kept) and makes `idx_embeddings_source` unique.

---

## Integration Points

- **taskapp, noteapp, eventapp, rawinputapp (file):** embed in a goroutine on create.
- **ingestbus:** embeds what it creates; the skip_classify path deletes and embeds again.
- **searchbus:** `EmbedQuery` (search-backend.md).
- **mcpapp:** `search_semantic`.
- **knowledgegapbus:** `Search`.
- **admin backfill-embeddings:** embeds sources that have no embedding at all.

---

## MCP Tool: search_semantic

```json
{
  "name": "search_semantic",
  "description": "Search across all your data using natural language.",
  "inputSchema": {
    "type": "object",
    "properties": {
      "query":        {"type": "string",  "description": "Natural language search query"},
      "source_types": {"type": "array",   "items": {"type": "string"}, "description": "Limit to: email, task, note, event, context, voice"},
      "limit":        {"type": "integer", "description": "Max results (default 10, max 25)"}
    },
    "required": ["query"]
  }
}
```

**Implementation:** `app/domain/mcpapp/mcpapp.go` → `toolSearchSemantic()` handler.
Unmarshal params → call `embeddingBus.Search()` → return ranked results.

---

## Configuration

| Env Var | Default | Notes |
|---------|---------|-------|
| `PLANNER_OLLAMA_ENABLED` | `true` | If false, embedder is nil and embedding operations are no-ops |
| `PLANNER_OLLAMA_URL` | `http://localhost:11434` | Ollama endpoint |

**Model:** `qwen3-embedding:0.6b` (1024 dimensions, configurable via `PLANNER_OLLAMA_EMBED_MODEL`).  
**Pull it:** `make ollama-pull-embed` or `docker exec planner-ollama ollama pull qwen3-embedding:0.6b`.

**Backfill:** Use `admin backfill-embeddings` to generate embeddings for entities created before v1.29. Uses Ollama locally (configurable via `PLANNER_OLLAMA_URL`, default `http://localhost:11434`).

---

## Migration

**Version:** 1.29  
**Description:** Add pgvector extension and embeddings table

```sql
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE embeddings (
    embedding_id  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    source_type   TEXT        NOT NULL,
    source_id     UUID        NOT NULL,
    content       TEXT        NOT NULL,
    embedding     vector(1024) NOT NULL,
    created_at    TIMESTAMP   NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMP   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_embeddings_source ON embeddings(source_type, source_id);
CREATE INDEX idx_embeddings_vector ON embeddings USING hnsw (embedding vector_cosine_ops);
```

**Docker:** Switch Postgres to pgvector-enabled image:
```yaml
db:
  image: pgvector/pgvector:pg17  # replaces postgres:16
```

---

## Testing

**Store layer** (`embeddingdb_test.go`): Use `dbtest` for real Postgres.
- Test Upsert, SearchByVector, DeleteBySource with fixture embeddings
- Assert cosine similarity ranking
- Verify ivfflat index works (large vector search is performant)

**Business layer** (`embeddingbus_test.go`): Mock Storer.
- Test EmbedAndStore replaces and IndexNext terminates (`embeddingbus_test.go`, real Postgres)
- Test Search calls Storer.SearchByVector
- Test nil embedder handling (graceful no-op)

**Foundation layer** (`embed/ollama_test.go`): Mock `/api/embed` endpoint.
- Verify HTTP POST format and dimensions
- Test timeout, non-200 responses

**Integration** (`apitest`): Test `search_semantic` MCP tool.
- Create entities → embed → search by query
- Assert results ranked by similarity

---

## Future Enhancements

1. **Hybrid search:** Combine semantic + SQL filters (e.g. "urgent tasks from last week")
2. **Reranking:** Second-pass scoring using Claude API for high-precision results
3. **Context summary rewrite:** Auto-update context summaries when new semantic content emerges
4. **Multi-modal embeddings:** If Ollama adds image embedding support
5. **Embedding streaming:** For large documents (currently embeds whole content at once)
6. **Vector clustering:** Find "islands" of related embeddings to surface patterns
