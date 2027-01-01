// Package searchapp searches tasks and notes by meaning and answers questions
// about them.
package searchapp

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/casebrophy/planner/app/sdk/errs"
	"github.com/casebrophy/planner/business/domain/searchbus"
	"github.com/casebrophy/planner/foundation/web"
)

const (
	defaultLimit     = 10
	maxLimit         = 25
	maxQuestionRunes = 500
)

type app struct {
	searchBus *searchbus.Business
}

func (a *app) related(ctx context.Context, r *http.Request) web.Encoder {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if err := validate(query); err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	limit := defaultLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return errs.Newf(errs.InvalidArgument, "limit must be a positive number")
		}
		limit = min(n, maxLimit)
	}

	items, err := a.searchBus.Related(ctx, query, limit)
	if err != nil {
		return errs.Newf(errs.Internal, "related: %s", err)
	}

	return Related{Items: toAppItems(items)}
}

func (a *app) ask(ctx context.Context, r *http.Request) web.Encoder {
	var input Question
	if err := web.Decode(r, &input); err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	question := strings.TrimSpace(input.Question)
	if err := validate(question); err != nil {
		return errs.New(errs.InvalidArgument, err)
	}

	answer, err := a.searchBus.Ask(ctx, question)
	if err != nil {
		if errors.Is(err, searchbus.ErrAnswerUnavailable) {
			return errs.New(errs.Unavailable, searchbus.ErrAnswerUnavailable)
		}
		return errs.Newf(errs.Internal, "ask: %s", err)
	}

	return Answer{Answer: answer.Text, Found: answer.Found, Sources: toAppItems(answer.Sources)}
}

func validate(query string) error {
	if query == "" {
		return errors.New("a question is required")
	}
	if len([]rune(query)) > maxQuestionRunes {
		return errors.New("the question is too long")
	}
	return nil
}
