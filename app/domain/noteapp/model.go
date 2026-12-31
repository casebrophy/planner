package noteapp

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/business/domain/notebus"
)

type Note struct {
	ID          string  `json:"id"`
	ContextID   *string `json:"contextId,omitempty"`
	TaskID      *string `json:"taskId,omitempty"`
	Content     string  `json:"content"`
	Source      string  `json:"source"`
	RawInputID  *string `json:"rawInputId,omitempty"`
	Unconfirmed bool    `json:"unconfirmed"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
	ArchivedAt  *string `json:"archivedAt,omitempty"`
}

func (n Note) Encode() ([]byte, string, error) {
	data, err := json.Marshal(n)
	return data, "application/json", err
}

type NewNote struct {
	ContextID *string `json:"contextId"`
	TaskID    *string `json:"taskId"`
	Content   string  `json:"content"`
	Source    string  `json:"source"`
}

type UpdateNote struct {
	ContextID *string `json:"contextId"`
	TaskID    *string `json:"taskId"`
	Content   *string `json:"content"`
	Source    *string `json:"source"`
	Archived  *bool   `json:"archived,omitempty"`
}

func ToAppNote(n notebus.Note) Note {
	an := Note{
		ID:        n.ID.String(),
		Content:   n.Content,
		Source:    n.Source,
		CreatedAt: n.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: n.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if n.ContextID != nil {
		s := n.ContextID.String()
		an.ContextID = &s
	}
	if n.TaskID != nil {
		s := n.TaskID.String()
		an.TaskID = &s
	}
	if n.RawInputID != nil {
		s := n.RawInputID.String()
		an.RawInputID = &s
	}
	an.Unconfirmed = n.Unconfirmed
	if n.ArchivedAt != nil {
		s := n.ArchivedAt.Format("2006-01-02T15:04:05Z07:00")
		an.ArchivedAt = &s
	}

	return an
}

func toAppNotes(ns []notebus.Note) []Note {
	notes := make([]Note, len(ns))
	for i, n := range ns {
		notes[i] = ToAppNote(n)
	}
	return notes
}

func toBusNewNote(nn NewNote) (notebus.NewNote, error) {
	bnn := notebus.NewNote{
		Content: nn.Content,
		Source:  nn.Source,
	}

	if nn.ContextID != nil {
		id, err := uuid.Parse(*nn.ContextID)
		if err != nil {
			return notebus.NewNote{}, fmt.Errorf("contextId: %w", err)
		}
		bnn.ContextID = &id
	}

	if nn.TaskID != nil {
		id, err := uuid.Parse(*nn.TaskID)
		if err != nil {
			return notebus.NewNote{}, fmt.Errorf("taskId: %w", err)
		}
		bnn.TaskID = &id
	}

	return bnn, nil
}

func toBusUpdateNote(un UpdateNote) (notebus.UpdateNote, error) {
	var bun notebus.UpdateNote

	if un.ContextID != nil {
		id, err := uuid.Parse(*un.ContextID)
		if err != nil {
			return notebus.UpdateNote{}, fmt.Errorf("contextId: %w", err)
		}
		bun.ContextID = &id
	}

	if un.TaskID != nil {
		id, err := uuid.Parse(*un.TaskID)
		if err != nil {
			return notebus.UpdateNote{}, fmt.Errorf("taskId: %w", err)
		}
		bun.TaskID = &id
	}

	bun.Content = un.Content
	bun.Source = un.Source
	bun.Archived = un.Archived

	return bun, nil
}
