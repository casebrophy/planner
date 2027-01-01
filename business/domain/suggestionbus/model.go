package suggestionbus

import (
	"time"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/business/types/suggestionstatus"
)

// The kinds of item a capture can become.
const (
	KindTask = "task"
	KindNote = "note"
)

// Suggestion is what an inbox item might be turned into. Nothing is created from it
// until the user accepts.
type Suggestion struct {
	RawInputID    uuid.UUID
	Status        suggestionstatus.Status
	SourceText    string
	Items         []Item
	Attempts      int
	NextAttemptAt *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Item is one task or note. Tasks have a title, description and due date, notes have
// content.
type Item struct {
	Kind        string
	Title       string
	Description string
	DueDate     *time.Time // A day in the user's timezone, without a time.
	Content     string
	DuplicateOf *TaskRef
}

// TaskRef points to a task the user already has.
type TaskRef struct {
	ID    uuid.UUID
	Title string
}

// Capture is an inbox item that has to be read.
type Capture struct {
	RawInputID uuid.UUID
	Text       string
	CreatedAt  time.Time
	Attempts   int // Failed attempts at reading this same text.
}

// Reply is what a Suggester returns. A note that is the capture word for word sets
// Whole instead of repeating it. DuplicateOf is the number of an open task in the
// prompt, or zero.
type Reply struct {
	Items []ReplyItem `json:"items"`
}

type ReplyItem struct {
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Description string `json:"description"`
	DueDate     string `json:"dueDate"`
	Content     string `json:"content"`
	Whole       bool   `json:"whole"`
	DuplicateOf int    `json:"duplicateOf"`
}
