package suggestiondb

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/business/domain/suggestionbus"
	"github.com/casebrophy/planner/business/types/suggestionstatus"
)

type suggestionDB struct {
	RawInputID    uuid.UUID       `db:"raw_input_id"`
	Status        string          `db:"status"`
	SourceText    string          `db:"source_text"`
	Items         json.RawMessage `db:"items"`
	Attempts      int             `db:"attempts"`
	NextAttemptAt *time.Time      `db:"next_attempt_at"`
	CreatedAt     time.Time       `db:"created_at"`
	UpdatedAt     time.Time       `db:"updated_at"`
}

// itemDB is the form an item has in the items column.
type itemDB struct {
	Kind           string     `json:"kind"`
	Title          string     `json:"title,omitempty"`
	Description    string     `json:"description,omitempty"`
	DueDate        *time.Time `json:"dueDate,omitempty"`
	Content        string     `json:"content,omitempty"`
	DuplicateOf    *uuid.UUID `json:"duplicateOf,omitempty"`
	DuplicateTitle string     `json:"duplicateTitle,omitempty"`
}

type captureDB struct {
	RawInputID uuid.UUID `db:"raw_input_id"`
	Text       string    `db:"raw_content"`
	CreatedAt  time.Time `db:"created_at"`
	Attempts   int       `db:"attempts"`
}

type taskRefDB struct {
	ID    uuid.UUID `db:"task_id"`
	Title string    `db:"title"`
}

type filedDB struct {
	Text string `db:"text"`
}

func toDBSuggestion(sg suggestionbus.Suggestion) (suggestionDB, error) {
	items := make([]itemDB, len(sg.Items))
	for i, item := range sg.Items {
		items[i] = itemDB{
			Kind:        item.Kind,
			Title:       item.Title,
			Description: item.Description,
			DueDate:     item.DueDate,
			Content:     item.Content,
		}
		if item.DuplicateOf != nil {
			items[i].DuplicateOf = &item.DuplicateOf.ID
			items[i].DuplicateTitle = item.DuplicateOf.Title
		}
	}

	data, err := json.Marshal(items)
	if err != nil {
		return suggestionDB{}, fmt.Errorf("marshal items: %w", err)
	}

	return suggestionDB{
		RawInputID:    sg.RawInputID,
		Status:        sg.Status.String(),
		SourceText:    sg.SourceText,
		Items:         data,
		Attempts:      sg.Attempts,
		NextAttemptAt: sg.NextAttemptAt,
		CreatedAt:     sg.CreatedAt,
		UpdatedAt:     sg.UpdatedAt,
	}, nil
}

func toBusSuggestion(sg suggestionDB) (suggestionbus.Suggestion, error) {
	var dbItems []itemDB
	if err := json.Unmarshal(sg.Items, &dbItems); err != nil {
		return suggestionbus.Suggestion{}, fmt.Errorf("unmarshal items: %w", err)
	}

	items := make([]suggestionbus.Item, len(dbItems))
	for i, item := range dbItems {
		items[i] = suggestionbus.Item{
			Kind:        item.Kind,
			Title:       item.Title,
			Description: item.Description,
			DueDate:     item.DueDate,
			Content:     item.Content,
		}
		if item.DuplicateOf != nil {
			items[i].DuplicateOf = &suggestionbus.TaskRef{ID: *item.DuplicateOf, Title: item.DuplicateTitle}
		}
	}

	return suggestionbus.Suggestion{
		RawInputID:    sg.RawInputID,
		Status:        suggestionstatus.MustParse(sg.Status),
		SourceText:    sg.SourceText,
		Items:         items,
		Attempts:      sg.Attempts,
		NextAttemptAt: sg.NextAttemptAt,
		CreatedAt:     sg.CreatedAt,
		UpdatedAt:     sg.UpdatedAt,
	}, nil
}

func toBusCapture(c captureDB) suggestionbus.Capture {
	return suggestionbus.Capture{
		RawInputID: c.RawInputID,
		Text:       c.Text,
		CreatedAt:  c.CreatedAt,
		Attempts:   c.Attempts,
	}
}
