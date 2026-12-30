package noteapp

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/business/domain/notebus"
)

func parseFilter(r *http.Request) (notebus.QueryFilter, error) {
	var filter notebus.QueryFilter

	if v := r.URL.Query().Get("context_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return notebus.QueryFilter{}, err
		}
		filter.ContextID = &id
	}

	if v := r.URL.Query().Get("task_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return notebus.QueryFilter{}, err
		}
		filter.TaskID = &id
	}

	if v := r.URL.Query().Get("source"); v != "" {
		filter.Source = &v
	}

	if v := r.URL.Query().Get("search"); v != "" {
		filter.Search = &v
	}

	if v := r.URL.Query().Get("include_archived"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return notebus.QueryFilter{}, fmt.Errorf("invalid include_archived value %q: %w", v, err)
		}
		filter.IncludeArchived = b
	}

	return filter, nil
}
