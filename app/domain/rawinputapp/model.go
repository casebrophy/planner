package rawinputapp

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/business/domain/notebus"
	"github.com/casebrophy/planner/business/domain/rawinputbus"
	"github.com/casebrophy/planner/business/domain/recordingbus"
	"github.com/casebrophy/planner/business/domain/taskbus"
	"github.com/casebrophy/planner/business/types/debriefstatus"
	"github.com/casebrophy/planner/business/types/rawinputsource"
	"github.com/casebrophy/planner/business/types/taskenergy"
	"github.com/casebrophy/planner/business/types/taskpriority"
	"github.com/casebrophy/planner/business/types/taskstatus"
)

type RawInput struct {
	ID          string          `json:"id"`
	SourceType  string          `json:"sourceType"`
	Status      string          `json:"status"`
	RawContent  string          `json:"rawContent"`
	ProcessedAt *string         `json:"processedAt,omitempty"`
	Error       *string         `json:"error,omitempty"`
	RetryCount  int             `json:"retryCount"`
	NextRetryAt *string         `json:"nextRetryAt,omitempty"`
	MaxRetries  int             `json:"maxRetries"`
	Result      json.RawMessage `json:"result,omitempty"`
	CreatedAt   string          `json:"createdAt"`
	Recording   *Recording      `json:"recording,omitempty"`
}

// Recording describes the audio an item was transcribed from.
type Recording struct {
	ID         string  `json:"id"`
	Status     string  `json:"status"`
	Error      *string `json:"error,omitempty"`
	DurationMS *int    `json:"durationMs,omitempty"`
}

func toAppRecording(rec recordingbus.Recording) *Recording {
	return &Recording{
		ID:         rec.ID.String(),
		Status:     rec.Status.String(),
		Error:      rec.Error,
		DurationMS: rec.DurationMS,
	}
}

func (r RawInput) Encode() ([]byte, string, error) {
	data, err := json.Marshal(r)
	return data, "application/json", err
}

func toAppRawInput(ri rawinputbus.RawInput) RawInput {
	a := RawInput{
		ID:         ri.ID.String(),
		SourceType: ri.SourceType.String(),
		Status:     ri.Status.String(),
		RawContent: ri.RawContent,
		Error:      ri.Error,
		RetryCount: ri.RetryCount,
		MaxRetries: ri.MaxRetries,
		Result:     ri.Result,
		CreatedAt:  ri.CreatedAt.Format(time.RFC3339),
	}
	if ri.ProcessedAt != nil {
		s := ri.ProcessedAt.Format(time.RFC3339)
		a.ProcessedAt = &s
	}
	if ri.NextRetryAt != nil {
		s := ri.NextRetryAt.Format(time.RFC3339)
		a.NextRetryAt = &s
	}
	return a
}

func toAppRawInputs(ris []rawinputbus.RawInput) []RawInput {
	items := make([]RawInput, len(ris))
	for i, ri := range ris {
		items[i] = toAppRawInput(ri)
	}
	return items
}

// NewCapture is the request body for typing something into the inbox.
type NewCapture struct {
	Content string `json:"content"`
}

// UpdateCapture is the request body for correcting the text of an inbox item.
type UpdateCapture struct {
	Content string `json:"content"`
}

// FileRequest is the request body for turning an inbox item into a task or a note.
type FileRequest struct {
	Kind        string  `json:"kind"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	DueDate     *string `json:"dueDate"`
	Content     string  `json:"content"`
	Keep        bool    `json:"keep"`
}

// FileResult reports what an inbox item was turned into.
type FileResult struct {
	Kind     string   `json:"kind"`
	ID       string   `json:"id"`
	RawInput RawInput `json:"rawInput"`
}

func (f FileResult) Encode() ([]byte, string, error) {
	data, err := json.Marshal(f)
	return data, "application/json", err
}

// toBusTask builds the task directly, rather than through taskbus.Create, so it can
// be written in the same transaction as the inbox item. Defaults mirror taskbus.Create.
func toBusTask(fr FileRequest, rawInputID uuid.UUID) (taskbus.Task, error) {
	title := strings.TrimSpace(fr.Title)
	if title == "" {
		return taskbus.Task{}, fmt.Errorf("title is required")
	}

	now := time.Now()
	task := taskbus.Task{
		ID:            uuid.New(),
		RawInputID:    &rawInputID,
		Title:         title,
		Description:   strings.TrimSpace(fr.Description),
		Status:        taskstatus.Open,
		Priority:      taskpriority.Medium,
		Energy:        taskenergy.Medium,
		DebriefStatus: debriefstatus.Pending,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if fr.DueDate != nil {
		t, err := time.Parse(time.RFC3339, *fr.DueDate)
		if err != nil {
			return taskbus.Task{}, fmt.Errorf("dueDate: %w", err)
		}
		task.DueDate = &t
	}

	return task, nil
}

// toBusNote builds the note directly for the same reason as toBusTask.
func toBusNote(fr FileRequest, ri rawinputbus.RawInput) notebus.Note {
	content := strings.TrimSpace(fr.Content)
	if content == "" {
		content = ri.RawContent
	}

	source := "manual"
	if ri.SourceType == rawinputsource.Voice || ri.SourceType == rawinputsource.Email {
		source = ri.SourceType.String()
	}

	now := time.Now()
	return notebus.Note{
		ID:         uuid.New(),
		Content:    content,
		Source:     source,
		RawInputID: &ri.ID,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}
