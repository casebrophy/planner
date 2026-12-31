package rawinputbus

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/casebrophy/planner/business/sdk/order"
	"github.com/casebrophy/planner/business/sdk/page"
	"github.com/casebrophy/planner/business/types/rawinputstatus"
	"github.com/casebrophy/planner/foundation/logger"
)

type Storer interface {
	Create(ctx context.Context, ri RawInput) error
	CreateWithTx(ctx context.Context, tx sqlx.ExtContext, ri RawInput) error
	Update(ctx context.Context, ri RawInput) error
	Query(ctx context.Context, filter QueryFilter, orderBy order.By, page page.Page) ([]RawInput, error)
	Count(ctx context.Context, filter QueryFilter) (int, error)
	QueryByID(ctx context.Context, id uuid.UUID) (RawInput, error)
	QueryRetryable(ctx context.Context, limit int) ([]RawInput, error)
	ResetForReprocess(ctx context.Context, id uuid.UUID) (RawInput, error)
	ResetForReingest(ctx context.Context, id uuid.UUID) (RawInput, error)
	UpdateSourceEntity(ctx context.Context, id uuid.UUID, entityID uuid.UUID, entityKind string) error
	Transition(ctx context.Context, id uuid.UUID, from rawinputstatus.Status, to rawinputstatus.Status) (RawInput, error)
	UpdateContent(ctx context.Context, id uuid.UUID, content string) (RawInput, error)
	FileWithTx(ctx context.Context, tx sqlx.ExtContext, id uuid.UUID, to rawinputstatus.Status, entityID uuid.UUID, entityKind string) (RawInput, error)
}

type Business struct {
	log    *logger.Logger
	storer Storer
}

func NewBusiness(log *logger.Logger, storer Storer) *Business {
	return &Business{log: log, storer: storer}
}

func (b *Business) Create(ctx context.Context, nri NewRawInput) (RawInput, error) {
	ri := newRawInput(nri)
	if err := b.storer.Create(ctx, ri); err != nil {
		return RawInput{}, fmt.Errorf("create: %w", err)
	}
	return ri, nil
}

// CreateWithTx creates a raw input as part of a larger transaction.
func (b *Business) CreateWithTx(ctx context.Context, tx sqlx.ExtContext, nri NewRawInput) (RawInput, error) {
	ri := newRawInput(nri)
	if err := b.storer.CreateWithTx(ctx, tx, ri); err != nil {
		return RawInput{}, fmt.Errorf("create with tx: %w", err)
	}
	return ri, nil
}

func newRawInput(nri NewRawInput) RawInput {
	createdAt := time.Now()
	if nri.CreatedAt != nil {
		createdAt = *nri.CreatedAt
	}
	status := rawinputstatus.Pending
	if nri.Status != nil {
		status = *nri.Status
	}
	return RawInput{
		ID:               uuid.New(),
		SourceType:       nri.SourceType,
		Status:           status,
		RawContent:       nri.RawContent,
		MaxRetries:       5,
		CreatedAt:        createdAt,
		SourceEntityID:   nri.SourceEntityID,
		SourceEntityKind: nri.SourceEntityKind,
		SkipClassify:     nri.SkipClassify,
		ReingestMode:     nri.ReingestMode,
	}
}

func (b *Business) Update(ctx context.Context, ri RawInput, uri UpdateRawInput) (RawInput, error) {
	if uri.Status != nil {
		ri.Status = *uri.Status
	}
	if uri.ProcessedAt != nil {
		ri.ProcessedAt = uri.ProcessedAt
	}
	if uri.Error != nil {
		ri.Error = uri.Error
	}
	if uri.RetryCount != nil {
		ri.RetryCount = *uri.RetryCount
	}
	if uri.NextRetryAt != nil {
		ri.NextRetryAt = uri.NextRetryAt
	}
	if uri.Result != nil {
		ri.Result = *uri.Result
	}
	if uri.UserCorrection != nil {
		ri.UserCorrection = uri.UserCorrection
	}
	if uri.SourceEntityID != nil {
		ri.SourceEntityID = uri.SourceEntityID
	}
	if uri.SourceEntityKind != nil {
		ri.SourceEntityKind = *uri.SourceEntityKind
	}
	if uri.SkipClassify != nil {
		ri.SkipClassify = *uri.SkipClassify
	}
	if uri.ReingestMode != nil {
		ri.ReingestMode = *uri.ReingestMode
	}
	if err := b.storer.Update(ctx, ri); err != nil {
		return RawInput{}, fmt.Errorf("update: %w", err)
	}
	return ri, nil
}

func (b *Business) MarkProcessing(ctx context.Context, ri RawInput) (RawInput, error) {
	s := rawinputstatus.Processing
	return b.Update(ctx, ri, UpdateRawInput{Status: &s})
}

func (b *Business) MarkProcessed(ctx context.Context, ri RawInput) (RawInput, error) {
	s := rawinputstatus.Processed
	now := time.Now()
	return b.Update(ctx, ri, UpdateRawInput{Status: &s, ProcessedAt: &now})
}

func (b *Business) MarkPartial(ctx context.Context, ri RawInput, errMsg string) (RawInput, error) {
	s := rawinputstatus.Partial
	now := time.Now()
	return b.Update(ctx, ri, UpdateRawInput{Status: &s, ProcessedAt: &now, Error: &errMsg})
}

func (b *Business) MarkFailed(ctx context.Context, ri RawInput, errMsg string) (RawInput, error) {
	// Use a detached context so we can still write to DB even if the
	// parent context was cancelled (e.g., request timeout).
	failCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	// Re-read the row so we don't clobber columns the pipeline wrote since the
	// caller fetched ri (e.g. extraction-step Result for observability).
	if fresh, err := b.storer.QueryByID(failCtx, ri.ID); err == nil {
		ri = fresh
	}
	s := rawinputstatus.Failed
	return b.Update(failCtx, ri, UpdateRawInput{Status: &s, Error: &errMsg})
}

// MarkForRetry schedules the next retry attempt for a raw_input that failed processing.
// ri should be the item as read before the current (failed) attempt.
// Increments retry_count and sets next_retry_at with exponential backoff.
// Sets status back to pending so the worker will pick it up again.
func (b *Business) MarkForRetry(ctx context.Context, ri RawInput, errMsg string) (RawInput, error) {
	newCount := ri.RetryCount + 1
	backoff := ComputeBackoff(newCount)
	nextRetry := time.Now().Add(backoff)
	s := rawinputstatus.Pending
	b.log.Info(ctx, "rawinputbus", "msg", "scheduling retry",
		"id", ri.ID, "retry_count", newCount, "next_retry_at", nextRetry)
	return b.Update(ctx, ri, UpdateRawInput{
		Status:      &s,
		RetryCount:  &newCount,
		NextRetryAt: &nextRetry,
		Error:       &errMsg,
	})
}

// ComputeBackoff returns the wait duration before the nth retry.
// Formula: 2^n minutes, capped at 30 minutes.
// Exported for testing.
func ComputeBackoff(retryCount int) time.Duration {
	d := time.Duration(math.Pow(2, float64(retryCount))) * time.Minute
	const maxBackoff = 30 * time.Minute
	if d > maxBackoff {
		return maxBackoff
	}
	return d
}

// QueryRetryable returns raw_inputs ready to process: status=pending
// where next_retry_at IS NULL or has passed.
func (b *Business) QueryRetryable(ctx context.Context, limit int) ([]RawInput, error) {
	items, err := b.storer.QueryRetryable(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("query retryable: %w", err)
	}
	return items, nil
}

// ResetForReprocess resets a raw_input to initial pending state for manual reprocessing.
// Clears retry_count, next_retry_at, and error.
// Only allows reprocessing if status is failed, pending, processed, or partial; returns error otherwise.
func (b *Business) ResetForReprocess(ctx context.Context, id uuid.UUID) (RawInput, error) {
	// Fetch the raw input to check its status
	ri, err := b.storer.QueryByID(ctx, id)
	if err != nil {
		return RawInput{}, fmt.Errorf("reset for reprocess: %w", err)
	}

	// Guard: only allow reprocessing if status is failed, pending, partial, or processed
	if ri.Status != rawinputstatus.Failed && ri.Status != rawinputstatus.Pending && ri.Status != rawinputstatus.Processed && ri.Status != rawinputstatus.Partial {
		return RawInput{}, fmt.Errorf("reset for reprocess: cannot reprocess item with status %s; only failed, pending, processed, or partial items can be reprocessed", ri.Status)
	}

	// Proceed with reset
	result, err := b.storer.ResetForReprocess(ctx, id)
	if err != nil {
		return RawInput{}, fmt.Errorf("reset for reprocess: %w", err)
	}
	return result, nil
}

// ResetForReingest resets a raw_input to pending state for entity-level reingest,
// setting skip_classify=true and reingest_mode=true to short-circuit classify and
// preserve confirmed state during reprocessing.
func (b *Business) ResetForReingest(ctx context.Context, id uuid.UUID) (RawInput, error) {
	ri, err := b.storer.QueryByID(ctx, id)
	if err != nil {
		return RawInput{}, fmt.Errorf("reset for reingest: %w", err)
	}

	if ri.Status == rawinputstatus.Processing {
		return RawInput{}, fmt.Errorf("reset for reingest: cannot reingest item with status %s; item is currently being processed", ri.Status)
	}

	result, err := b.storer.ResetForReingest(ctx, id)
	if err != nil {
		return RawInput{}, fmt.Errorf("reset for reingest: %w", err)
	}
	return result, nil
}

// RecoverStuck finds raw_inputs stuck in "processing" and marks them failed.
func (b *Business) RecoverStuck(ctx context.Context, threshold time.Duration) (int, error) {
	processingStatus := rawinputstatus.Processing
	items, err := b.storer.Query(ctx, QueryFilter{Status: &processingStatus}, DefaultOrderBy, page.New(1, 100))
	if err != nil {
		return 0, fmt.Errorf("query stuck: %w", err)
	}
	cutoff := time.Now().Add(-threshold)
	var recovered int
	for _, ri := range items {
		if ri.CreatedAt.Before(cutoff) {
			errMsg := fmt.Sprintf("recovered: stuck in processing for longer than %s", threshold)
			if _, err := b.MarkFailed(ctx, ri, errMsg); err != nil {
				b.log.Error(ctx, "rawinputbus", "msg", "failed to recover stuck raw_input", "id", ri.ID, "error", err)
				continue
			}
			recovered++
		}
	}
	return recovered, nil
}

func (b *Business) Query(ctx context.Context, filter QueryFilter, orderBy order.By, pg page.Page) ([]RawInput, error) {
	ris, err := b.storer.Query(ctx, filter, orderBy, pg)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	return ris, nil
}

func (b *Business) Count(ctx context.Context, filter QueryFilter) (int, error) {
	n, err := b.storer.Count(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("count: %w", err)
	}
	return n, nil
}

func (b *Business) QueryByID(ctx context.Context, id uuid.UUID) (RawInput, error) {
	ri, err := b.storer.QueryByID(ctx, id)
	if err != nil {
		return RawInput{}, fmt.Errorf("query by id[%s]: %w", id, err)
	}
	return ri, nil
}

func (b *Business) UpdateSourceEntity(ctx context.Context, id uuid.UUID, entityID uuid.UUID, entityKind string) error {
	if err := b.storer.UpdateSourceEntity(ctx, id, entityID, entityKind); err != nil {
		return fmt.Errorf("update source entity[%s]: %w", id, err)
	}
	return nil
}

// FileWithTx records that an inbox item was turned into an entity. The item leaves
// the inbox unless keep is true, which is for captures that hold more than one thing.
// Returns sqldb.ErrDBNotFound if the item is not in the inbox, so the same capture
// can't be filed twice.
func (b *Business) FileWithTx(ctx context.Context, tx sqlx.ExtContext, id uuid.UUID, entityID uuid.UUID, entityKind string, keep bool) (RawInput, error) {
	to := rawinputstatus.Processed
	if keep {
		to = rawinputstatus.Inbox
	}
	ri, err := b.storer.FileWithTx(ctx, tx, id, to, entityID, entityKind)
	if err != nil {
		return RawInput{}, fmt.Errorf("file with tx[%s]: %w", id, err)
	}
	return ri, nil
}

// UpdateContent replaces the text of an item that is still in the inbox, for fixing
// a bad transcription before filing it.
func (b *Business) UpdateContent(ctx context.Context, id uuid.UUID, content string) (RawInput, error) {
	ri, err := b.storer.UpdateContent(ctx, id, content)
	if err != nil {
		return RawInput{}, fmt.Errorf("update content[%s]: %w", id, err)
	}
	return ri, nil
}

// Discard removes an item from the inbox. The row is kept so it can be restored.
func (b *Business) Discard(ctx context.Context, id uuid.UUID) (RawInput, error) {
	ri, err := b.storer.Transition(ctx, id, rawinputstatus.Inbox, rawinputstatus.Discarded)
	if err != nil {
		return RawInput{}, fmt.Errorf("discard[%s]: %w", id, err)
	}
	return ri, nil
}

// Restore puts a discarded item back in the inbox.
func (b *Business) Restore(ctx context.Context, id uuid.UUID) (RawInput, error) {
	ri, err := b.storer.Transition(ctx, id, rawinputstatus.Discarded, rawinputstatus.Inbox)
	if err != nil {
		return RawInput{}, fmt.Errorf("restore[%s]: %w", id, err)
	}
	return ri, nil
}
