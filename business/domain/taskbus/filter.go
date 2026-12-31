package taskbus

import (
	"time"

	"github.com/casebrophy/planner/business/types/taskpriority"
	"github.com/casebrophy/planner/business/types/taskstatus"
	"github.com/google/uuid"
)

type QueryFilter struct {
	ID              *uuid.UUID
	Status          *taskstatus.Status
	Priority        *taskpriority.Priority
	ContextID       *uuid.UUID
	StartDueDate    *time.Time
	EndDueDate      *time.Time
	ExcludeStatuses []taskstatus.Status
	HasRecurrence   *bool
	Search          *string
	IncludeArchived bool
}
