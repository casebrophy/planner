package searchbus

import (
	"time"

	"github.com/google/uuid"
)

// The kinds of item that can be found.
const (
	KindTask = "task"
	KindNote = "note"
)

// Item is a task or a note that a search found.
type Item struct {
	Kind        string
	ID          uuid.UUID
	Title       string // Empty for notes, which have none.
	Content     string // The description of a task, or the text of a note.
	Status      string // Empty for notes.
	Archived    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DueDate     *time.Time
	CompletedAt *time.Time
	Similarity  float64 // Zero for items found by keyword.
}

// Answer is the reply to a question.
type Answer struct {
	Text    string
	Found   bool
	Sources []Item
}

// Reply is what an Answerer returns. Used holds the numbers of the items in the
// prompt that the answer was drawn from.
type Reply struct {
	Answer string `json:"answer"`
	Found  bool   `json:"found"`
	Used   []int  `json:"used"`
}
