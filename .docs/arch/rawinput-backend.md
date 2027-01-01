# RawInput Backend System

> Raw inputs are the entry point for all user-provided content (voice, email). Each raw_input record stores the original text and tracks async processing state through a retry-aware pipeline. The background IngestWorker polls for pending items, dispatches them to the ingest pipeline, and applies exponential-backoff retry logic. Failed items can be manually reset via the reprocess endpoint.

## Core Types

### Business Layer

```go
type RawInput struct {
	ID               uuid.UUID
	SourceType       rawinputsource.Source
	Status           rawinputstatus.Status
	RawContent       string
	ProcessedAt      *time.Time
	Error            *string
	RetryCount       int
	NextRetryAt      *time.Time
	MaxRetries       int
	Result           json.RawMessage  // structured extraction result on success
	CreatedAt        time.Time
	UserCorrection   *string          // free-text override from user clarification
	SourceEntityID   *uuid.UUID       // reference to task/note for reingest traceability
	SourceEntityKind string           // task|note|context for source entity
	SkipClassify     bool             // when true, skip classification on reprocess
	ReingestMode     bool             // when true, ingest in reprocessing mode
}

type NewRawInput struct {
	SourceType       rawinputsource.Source
	RawContent       string
	SourceEntityID   *uuid.UUID       // optional: link to source task/note
	SourceEntityKind string           // optional: kind of source entity
	SkipClassify     bool             // optional: skip classification
	ReingestMode     bool             // optional: reprocess existing item
	Status           *rawinputstatus.Status  // optional: override default Pending
}

type UpdateRawInput struct {
	Status           *rawinputstatus.Status
	ProcessedAt      *time.Time
	Error            *string
	RetryCount       *int
	NextRetryAt      *time.Time
	Result           *json.RawMessage
	UserCorrection   *string
	SourceEntityID   *uuid.UUID       // nullable: link to source task/note
	SourceEntityKind *string          // nullable: kind of source entity
	SkipClassify     *bool            // optional: skip classification on reprocess
	ReingestMode     *bool            // optional: reprocess mode flag
}

type QueryFilter struct {
	Status     *rawinputstatus.Status
	SourceType *rawinputsource.Source
}

const (
	OrderByCreatedAt = "created_at"
	OrderByStatus    = "status"
)

var DefaultOrderBy = order.NewBy(OrderByCreatedAt, order.DESC)
```

### Enum Types

**rawinputstatus.Status**: `Pending`, `Processing`, `Processed`, `Partial`, `Failed`

**rawinputsource.Source**: `Email`, `Transaction`, `Voice`, `File`, `Manual` (new in v1.38)

### Storer Interface

```go
type Storer interface {
	Create(ctx context.Context, ri RawInput) error
	Update(ctx context.Context, ri RawInput) error
	Query(ctx context.Context, filter QueryFilter, orderBy order.By, page page.Page) ([]RawInput, error)
	Count(ctx context.Context, filter QueryFilter) (int, error)
	QueryByID(ctx context.Context, id uuid.UUID) (RawInput, error)
	QueryRetryable(ctx context.Context, limit int) ([]RawInput, error)
	ResetForReprocess(ctx context.Context, id uuid.UUID) (RawInput, error)
	ResetForReingest(ctx context.Context, id uuid.UUID) (RawInput, error)  // sets skip_classify=true, reingest_mode=true
	UpdateSourceEntity(ctx context.Context, id uuid.UUID, entityID uuid.UUID, entityKind string) error  // NEW in v1.38
}
```

### App Layer DTO

```go
type RawInput struct {
	ID              string          `json:"id"`
	SourceType      string          `json:"sourceType"`
	Status          string          `json:"status"`
	RawContent      string          `json:"rawContent"`
	ProcessedAt     *string         `json:"processedAt,omitempty"`
	Error           *string         `json:"error,omitempty"`
	RetryCount      int             `json:"retryCount"`
	NextRetryAt     *string         `json:"nextRetryAt,omitempty"`
	MaxRetries      int             `json:"maxRetries"`
	Result          json.RawMessage `json:"result,omitempty"`
	CreatedAt       string          `json:"createdAt"`
	UserCorrection  *string         `json:"userCorrection,omitempty"`
}
```

### Store Layer

```go
type rawInputDB struct {
	ID               uuid.UUID        `db:"raw_input_id"`
	SourceType       string           `db:"source_type"`
	Status           string           `db:"status"`
	RawContent       string           `db:"raw_content"`
	ProcessedAt      *time.Time       `db:"processed_at"`
	Error            *string          `db:"error"`
	RetryCount       int              `db:"retry_count"`
	NextRetryAt      *time.Time       `db:"next_retry_at"`
	MaxRetries       int              `db:"max_retries"`
	Result           *json.RawMessage `db:"result"`
	CreatedAt        time.Time        `db:"created_at"`
	UserCorrection   *string          `db:"user_correction"`
	SourceEntityID   uuid.NullUUID    `db:"source_entity_id"`        // NEW in v1.38
	SourceEntityKind sql.NullString   `db:"source_entity_kind"`      // NEW in v1.38
	SkipClassify     bool             `db:"skip_classify"`           // NEW in v1.38
	ReingestMode     bool             `db:"reingest_mode"`           // NEW in v1.38
}
```

## File Map

### App Layer (app/domain/rawinputapp/)
- `rawinputapp.go` — **queryAll()**, **queryByID()**, **reprocess()** handler methods
- `model.go` — RawInput DTO + **toAppRawInput()**, **toAppRawInputs()** converters
- `route.go` — **Routes.Add()** wires Store → Business → Handlers with auth; registers 3 routes
- `filter.go` — **parseFilter()** parses ?status= and ?source_type= query params
- `order.go` — **parseOrder()** parses ?orderBy=created_at|status

### Business Layer (business/domain/rawinputbus/)
- `rawinputbus.go` — **Create()** with MaxRetries=5 default; **Update()** partial patch; **MarkProcessing/MarkProcessed/MarkPartial/MarkFailed/MarkForRetry()** status transitions (MarkFailed re-reads the row before updating so it doesn't clobber columns the pipeline wrote since the caller fetched, e.g. extraction-step Result); **ComputeBackoff()** exponential backoff (2^n min, cap 30min); **QueryRetryable()**, **ResetForReprocess()**, **ResetForReingest()** (sets skip_classify+reingest_mode=true, blocks if processing), **RecoverStuck()**, **Query/Count/QueryByID**; **UpdateSourceEntity()** (NEW in v1.38) updates source link
- `model.go` — RawInput, NewRawInput, UpdateRawInput types (all include v1.38 fields)
- `filter.go` — QueryFilter struct (Status, SourceType)
- `order.go` — OrderByCreatedAt, OrderByStatus constants; DefaultOrderBy = created_at DESC

### Store Layer (business/domain/rawinputbus/stores/rawinputdb/)
- `rawinputdb.go` — **Create/Update/Query/Count/QueryByID/QueryRetryable/ResetForReprocess/ResetForReingest** SQL methods; **UpdateSourceEntity()** (NEW in v1.38) updates source_entity_id+source_entity_kind
- `model.go` — rawInputDB struct + **toDBRawInput()**, **toBusRawInput()**, **toBusRawInputs()** converters (all handle v1.38 fields with nullable/bool conversions)
- `filter.go` — **applyFilter()** WHERE clauses for Status, SourceType
- `order.go` — orderByFields map; **orderByClause()** maps constants → SQL columns

## Impact Callouts

### ⚠ RawInput business model (business/domain/rawinputbus/model.go)
Changing this struct affects:
- `rawinputbus.go` — all method parameters and return types
- `rawinputdb/model.go` — toDBRawInput/toBusRawInput field mapping
- `rawinputdb/rawinputdb.go` — INSERT/UPDATE/SELECT SQL column lists
- `rawinputapp/model.go` — toAppRawInput() field mapping (note: app DTO does NOT expose v1.38 fields)
- `business/sdk/worker/ingestworker.go` — uses RetryCount and MaxRetries for retry logic
- Migration SQL required for DB column changes

**v1.38 additions:** SourceEntityID, SourceEntityKind, SkipClassify, ReingestMode require:
- Migration: 4 new columns (source_entity_id UUID, source_entity_kind TEXT, skip_classify BOOL, reingest_mode BOOL)
- Converters: uuid.NullUUID and sql.NullString handling
- DB indexes: partial index on (source_entity_kind, source_entity_id)

### ⚠ UpdateRawInput (business/domain/rawinputbus/model.go)
Update() applies partial fields using nil-check pattern. Does NOT support clearing NextRetryAt to NULL — use ResetForReprocess() instead. max_retries is immutable after create.

### ⚠ Result field (business/domain/rawinputbus/model.go)
Stores JSON result of successful processing (extracted tasks, events, notes):
- `rawinputbus.go` — Update() and UpdateRawInput allow Result to be set
- `ingestbus/ingestbus.go` — ProcessRawInputByID() populates result after extraction
- `rawinputapp/model.go` — toAppRawInput() includes result in response (omitted if null)

### ⚠ Storer interface (business/domain/rawinputbus/rawinputbus.go)
Adding/changing methods affects:
- `rawinputdb/rawinputdb.go` — must implement
- `business/sdk/worker/ingestworker.go` — RawInputQueuer is a subset of Storer

**v1.38 addition:** UpdateSourceEntity(ctx, id, entityID, entityKind error) for linking raw_input to a task/note after extraction. Use case: re-ingesting requires tracing back to original source entity.

### ⚠ RetryCount / NextRetryAt / MaxRetries
These power the retry state machine. Changing them requires updates to:
- `rawinputbus.go` — MarkForRetry(), ComputeBackoff(), ResetForReprocess()
- `rawinputdb/rawinputdb.go` — QueryRetryable() WHERE clause, ResetForReprocess() UPDATE
- `business/sdk/worker/ingestworker.go` — terminal check: RetryCount+1 >= MaxRetries

### ⚠ ResetForReprocess() guard (business/domain/rawinputbus/rawinputbus.go)
Reprocess is guarded: only allowed when status is `failed`, `pending`, `processed`, or `partial`. Enables retry of already-processed or partially-failed items for re-extraction.
Affects:
- `rawinputapp/rawinputapp.go` — **reprocess()** handler: error handling for invalid state (returns InvalidArgument if not failed/pending/processed)
- Callers that invoke ResetForReprocess — must expect error if item is currently being processed

## Status State Machine

```
pending → processing → processed (terminal success)
                     → partial   (terminal, some entities failed to create — error has details)
                     → failed    (terminal, RetryCount >= MaxRetries)
pending ← (snoozed)  ← MarkForRetry() + exponential backoff NextRetryAt
pending ← ResetForReprocess() (manual reset, allowed from failed/pending/processed/partial, RetryCount=0, error=nil)
pending ← ResetForReingest() (entity reingest, allowed from any non-processing status, sets skip_classify+reingest_mode=true)
processing ✗ ResetForReprocess() — guard blocks reprocessing of items currently being processed
processing ✗ ResetForReingest() — guard blocks reingest of items currently being processed
```

### Inbox statuses

```
capture → inbox → processed   (filed as a task or note)
             ↓ ↑
          discarded           (deleted, restorable)
```

With `PLANNER_FEATURES_AUTOMATION` off (the default), captures of every kind stop at `inbox` and the worker below does not run. The pending → processing flow applies only when it is on.

## Async Processing Flow

```
Voice/Email arrives → EnqueueText()/EnqueueEmail() → rawinputbus.Create() → status=pending

IngestWorker (every 30s):
  QueryRetryable(20) — WHERE status='pending' AND (next_retry_at IS NULL OR <= NOW())
  → per item: MarkProcessing() → ProcessRawInputByID() → MarkProcessed()+Result
  → on error: MarkForRetry() (backoff) or MarkFailed() (terminal)

Manual: POST /raw-inputs/{id}/reprocess → ResetForReprocess()
```

## Routes

| Method | Path | Handler |
|--------|------|---------|
| GET | /api/v1/raw-inputs | queryAll — filters: status, source_type, search; orderBy: created_at, status |
| GET | /api/v1/raw-inputs/{raw_input_id} | queryByID |
| POST | /api/v1/raw-inputs | create — `{content}`; saved whole with status `inbox` |
| PUT | /api/v1/raw-inputs/{raw_input_id} | update — `{content}`; corrects the text while the item is in the inbox |
| POST | /api/v1/raw-inputs/{raw_input_id}/file | file — `{kind: task\|note, title, description, dueDate, content, keep}`; creates the task or note and moves the item to `processed` in one transaction, unless `keep` |
| POST | /api/v1/raw-inputs/{raw_input_id}/accept | accept — several tasks and notes at once, see suggestion-backend.md |
| POST | /api/v1/raw-inputs/{raw_input_id}/suggest | suggest — read the item again |
| POST | /api/v1/raw-inputs/{raw_input_id}/discard | discard — `inbox` → `discarded` |
| POST | /api/v1/raw-inputs/{raw_input_id}/restore | restore — `discarded` → `inbox` |
| POST | /api/v1/raw-inputs/{raw_input_id}/reprocess | reprocess — resets to pending, clears retry state |

All routes require `X-API-Key` header authentication.

## Migration History

### v1.49: Recordings
Adds the `recordings` table, one row per recorded raw input. See recording-backend.md.

### v1.48: Inbox and archive
Allows status `inbox` and `discarded`, moves unprocessed captures to `inbox`, and adds `archived_at` to `tasks` and `notes`.

### v1.38: Add reingest tracking fields
```sql
ALTER TABLE raw_inputs ADD COLUMN source_entity_id UUID NULL;
ALTER TABLE raw_inputs ADD COLUMN source_entity_kind TEXT NULL;
ALTER TABLE raw_inputs ADD COLUMN skip_classify BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE raw_inputs ADD COLUMN reingest_mode BOOLEAN NOT NULL DEFAULT FALSE;

-- Add 'manual' to source_type enum
ALTER TABLE raw_inputs DROP CONSTRAINT raw_inputs_source_type_check;
ALTER TABLE raw_inputs ADD CONSTRAINT raw_inputs_source_type_check 
  CHECK (source_type IN ('email', 'transaction', 'voice', 'file', 'manual'));

-- Index for reingest lookups
CREATE INDEX idx_raw_inputs_source_entity ON raw_inputs (source_entity_kind, source_entity_id) 
  WHERE source_entity_id IS NOT NULL;
```

## Cross-Domain Dependencies

- **ingestbus** — EnqueueEmail()/EnqueueText() create raw_input records; ProcessRawInputByID() implements RawInputProcessor interface for IngestWorker
- **voiceingestapp** — HTTP handler calls ingestbus.EnqueueText(); returns rawInputId immediately (async)
- **emailbus** — SMTP server calls ingestbus.EnqueueEmail() for incoming emails
- **emails table** — has FK raw_input_id → raw_inputs(raw_input_id)
- **main.go** — instantiates IngestWorker, runs as goroutine; wires rawinputapp.Routes
- **reingestbus** (v1.38+) — calls UpdateSourceEntity() to link raw_input to extracted entity after reingest
