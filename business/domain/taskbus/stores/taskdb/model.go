package taskdb

import (
	"time"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/business/domain/taskbus"
	"github.com/casebrophy/planner/business/types/debriefstatus"
	"github.com/casebrophy/planner/business/types/taskenergy"
	"github.com/casebrophy/planner/business/types/taskpriority"
	"github.com/casebrophy/planner/business/types/taskstatus"
)

type taskDB struct {
	ID                 uuid.UUID  `db:"task_id"`
	ContextID          *uuid.UUID `db:"context_id"`
	RawInputID         *uuid.UUID `db:"raw_input_id"`
	Title              string     `db:"title"`
	Description        string     `db:"description"`
	Status             string     `db:"status"`
	Priority           string     `db:"priority"`
	Energy             string     `db:"energy"`
	DurationMin        *int       `db:"duration_min"`
	DueDate            *time.Time `db:"due_date"`
	ScheduledAt        *time.Time `db:"scheduled_at"`
	ExpectedUpdateDays *float64   `db:"expected_update_days"`
	LastThreadAt       *time.Time `db:"last_thread_at"`
	BlockedReason      string     `db:"blocked_reason"`
	DebriefStatus      string     `db:"debrief_status"`
	CreatedAt          time.Time  `db:"created_at"`
	UpdatedAt          time.Time  `db:"updated_at"`
	CompletedAt        *time.Time `db:"completed_at"`
	RecurrenceRule     *string    `db:"recurrence_rule"`
	RecurrenceParentID *uuid.UUID `db:"recurrence_parent_id"`
	TrackOutcome       bool       `db:"track_outcome"`
	Unconfirmed        bool       `db:"unconfirmed"`
	ArchivedAt         *time.Time `db:"archived_at"`
}

func toDBTask(t taskbus.Task) taskDB {
	return taskDB{
		ID:                 t.ID,
		ContextID:          t.ContextID,
		RawInputID:         t.RawInputID,
		Title:              t.Title,
		Description:        t.Description,
		Status:             t.Status.String(),
		Priority:           t.Priority.String(),
		Energy:             t.Energy.String(),
		DurationMin:        t.DurationMin,
		DueDate:            t.DueDate,
		ScheduledAt:        t.ScheduledAt,
		ExpectedUpdateDays: t.ExpectedUpdateDays,
		LastThreadAt:       t.LastThreadAt,
		BlockedReason:      t.BlockedReason,
		DebriefStatus:      t.DebriefStatus.String(),
		CreatedAt:          t.CreatedAt,
		UpdatedAt:          t.UpdatedAt,
		CompletedAt:        t.CompletedAt,
		RecurrenceRule:     t.RecurrenceRule,
		RecurrenceParentID: t.RecurrenceParentID,
		TrackOutcome:       t.TrackOutcome,
		Unconfirmed:        t.Unconfirmed,
		ArchivedAt:         t.ArchivedAt,
	}
}

func toBusTask(t taskDB) taskbus.Task {
	return taskbus.Task{
		ID:                 t.ID,
		ContextID:          t.ContextID,
		RawInputID:         t.RawInputID,
		Title:              t.Title,
		Description:        t.Description,
		Status:             taskstatus.MustParse(t.Status),
		Priority:           taskpriority.MustParse(t.Priority),
		Energy:             taskenergy.MustParse(t.Energy),
		DurationMin:        t.DurationMin,
		DueDate:            t.DueDate,
		ScheduledAt:        t.ScheduledAt,
		ExpectedUpdateDays: t.ExpectedUpdateDays,
		LastThreadAt:       t.LastThreadAt,
		BlockedReason:      t.BlockedReason,
		DebriefStatus:      debriefstatus.MustParse(t.DebriefStatus),
		CreatedAt:          t.CreatedAt,
		UpdatedAt:          t.UpdatedAt,
		CompletedAt:        t.CompletedAt,
		RecurrenceRule:     t.RecurrenceRule,
		RecurrenceParentID: t.RecurrenceParentID,
		TrackOutcome:       t.TrackOutcome,
		Unconfirmed:        t.Unconfirmed,
		ArchivedAt:         t.ArchivedAt,
	}
}

func toBusTasks(ts []taskDB) []taskbus.Task {
	tasks := make([]taskbus.Task, len(ts))
	for i, t := range ts {
		tasks[i] = toBusTask(t)
	}
	return tasks
}
