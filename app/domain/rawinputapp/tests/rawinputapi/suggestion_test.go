package rawinputapi_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/app/domain/rawinputapp"
	"github.com/casebrophy/planner/app/sdk/apitest"
	"github.com/casebrophy/planner/app/sdk/mux"
	"github.com/casebrophy/planner/business/domain/notebus"
	"github.com/casebrophy/planner/business/domain/suggestionbus"
	"github.com/casebrophy/planner/business/domain/suggestionbus/stores/suggestiondb"
	"github.com/casebrophy/planner/business/domain/taskbus"
	"github.com/casebrophy/planner/business/sdk/page"
)

type fakeSuggester struct {
	reply  suggestionbus.Reply
	err    error
	prompt string
}

func (f *fakeSuggester) Suggest(_ context.Context, prompt string) (suggestionbus.Reply, error) {
	f.prompt = prompt
	return f.reply, f.err
}

func newSuggestionTest(t *testing.T, name string) (*apitest.Test, *suggestionbus.Business, *fakeSuggester) {
	t.Helper()

	denver, err := time.LoadLocation("America/Denver")
	if err != nil {
		t.Fatal(err)
	}

	suggester := &fakeSuggester{}
	var bus *suggestionbus.Business
	test := apitest.New(t, name, func(cfg *mux.Config) {
		cfg.Automation = false
		bus = suggestionbus.NewBusiness(cfg.Log, suggestiondb.NewStore(cfg.Log, cfg.DB), suggester, denver)
		cfg.SuggestionBus = bus
	})
	return test, bus, suggester
}

func suggestNext(t *testing.T, bus *suggestionbus.Business, want bool) {
	t.Helper()

	more, err := bus.SuggestNext(context.Background())
	if err != nil {
		t.Fatalf("SuggestNext: %s", err)
	}
	if more != want {
		t.Fatalf("SuggestNext: expected %v, got %v", want, more)
	}
}

func capture(t *testing.T, test *apitest.Test, text string) rawinputapp.RawInput {
	t.Helper()

	var item rawinputapp.RawInput
	call(t, test, http.MethodPost, "/api/v1/raw-inputs", map[string]string{"content": text}, http.StatusOK, &item)
	if item.Suggestion == nil || item.Suggestion.Status != "pending" {
		t.Fatalf("expected a new capture to be waiting for a suggestion, got %+v", item.Suggestion)
	}
	return item
}

func suggestionOf(t *testing.T, test *apitest.Test, id string) *rawinputapp.Suggestion {
	t.Helper()

	var item rawinputapp.RawInput
	call(t, test, http.MethodGet, "/api/v1/raw-inputs/"+id, nil, http.StatusOK, &item)
	return item.Suggestion
}

func Test_SuggestionAccepted(t *testing.T) {
	t.Parallel()

	test, bus, suggester := newSuggestionTest(t, "Test_SuggestionAccepted")
	ctx := context.Background()

	existing, err := test.DB.BusDomain.Task.Create(ctx, taskbus.NewTask{Title: "Call the vet"})
	if err != nil {
		t.Fatal(err)
	}

	const text = "Call the vet on 555-123-4567 and buy dog food by Friday. The dog weighs 21 kilos."
	item := capture(t, test, text)

	suggester.reply = suggestionbus.Reply{Items: []suggestionbus.ReplyItem{
		{Kind: "task", Title: "Call the vet", Description: "On [PHONE-1]", DuplicateOf: 1},
		{Kind: "task", Title: " Buy dog food ", DueDate: "2026-03-06", DuplicateOf: 99},
		{Kind: "note", Whole: true},
		{Kind: "task", Title: ""},
		{Kind: "note", Content: "  "},
		{Kind: "event", Title: "Not a kind"},
	}}
	suggestNext(t, bus, true)
	suggestNext(t, bus, false)

	if strings.Contains(suggester.prompt, "555-123-4567") || !strings.Contains(suggester.prompt, "[PHONE-1]") {
		t.Error("expected the phone number to be hidden from the model")
	}

	// Unusable items are dropped, hidden numbers are back, and nothing exists yet.
	sg := suggestionOf(t, test, item.ID)
	if sg == nil || sg.Status != "done" || len(sg.Items) != 3 {
		t.Fatalf("unexpected suggestion: %+v", sg)
	}
	if got := sg.Items[0]; got.Description != "On 555-123-4567" || got.DuplicateOf == nil || got.DuplicateOf.ID != existing.ID.String() {
		t.Errorf("unexpected first item: %+v", got)
	}
	if got := sg.Items[1]; got.Title != "Buy dog food" || got.DueDate != "2026-03-06" || got.DuplicateOf != nil {
		t.Errorf("unexpected second item: %+v", got)
	}
	if got := sg.Items[2].Content; got != text {
		t.Errorf("expected the whole capture as the note, got %q", got)
	}
	if n, err := test.DB.BusDomain.Task.Count(ctx, taskbus.QueryFilter{}); err != nil || n != 1 {
		t.Errorf("expected nothing to be created before accepting, got %d tasks, %v", n, err)
	}

	// One bad item means none of them are created.
	url := "/api/v1/raw-inputs/" + item.ID + "/accept"
	call(t, test, http.MethodPost, url, `not an object`, http.StatusBadRequest, nil)
	call(t, test, http.MethodPost, url, rawinputapp.AcceptRequest{}, http.StatusBadRequest, nil)
	call(t, test, http.MethodPost, url, rawinputapp.AcceptRequest{Items: []rawinputapp.FileRequest{
		{Kind: "task", Title: "Buy dog food"}, {Kind: "task"},
	}}, http.StatusBadRequest, nil)
	if n, err := test.DB.BusDomain.Task.Count(ctx, taskbus.QueryFilter{}); err != nil || n != 1 {
		t.Errorf("expected a bad request to create nothing, got %d tasks, %v", n, err)
	}

	accept := rawinputapp.AcceptRequest{Items: []rawinputapp.FileRequest{
		{Kind: "task", Title: "Buy dog food"}, {Kind: "note", Content: "The dog weighs 21 kilos."},
	}}
	var result rawinputapp.AcceptResult
	call(t, test, http.MethodPost, url, accept, http.StatusOK, &result)
	if len(result.Items) != 2 || result.RawInput.Status != "processed" || result.RawInput.Suggestion != nil {
		t.Fatalf("unexpected result: %+v", result)
	}

	task, err := test.DB.BusDomain.Task.QueryByID(ctx, uuid.MustParse(result.Items[0].ID))
	if err != nil || task.Title != "Buy dog food" || task.RawInputID == nil || task.RawInputID.String() != item.ID {
		t.Errorf("unexpected task: %+v, %v", task, err)
	}
	notes, err := test.DB.BusDomain.Note.Query(ctx, notebus.QueryFilter{}, notebus.DefaultOrderBy, page.New(1, 10))
	if err != nil || len(notes) != 1 || notes[0].Content != "The dog weighs 21 kilos." {
		t.Errorf("unexpected notes: %+v, %v", notes, err)
	}

	// Accepting twice doesn't create anything twice.
	call(t, test, http.MethodPost, url, accept, http.StatusNotFound, nil)
	if n, err := test.DB.BusDomain.Task.Count(ctx, taskbus.QueryFilter{}); err != nil || n != 2 {
		t.Errorf("expected 2 tasks, got %d, %v", n, err)
	}
}

func Test_SuggestionIsReadAgain(t *testing.T) {
	t.Parallel()

	test, bus, suggester := newSuggestionTest(t, "Test_SuggestionIsReadAgain")

	item := capture(t, test, "call the bet")
	url := "/api/v1/raw-inputs/" + item.ID
	suggester.reply = suggestionbus.Reply{Items: []suggestionbus.ReplyItem{{Kind: "task", Title: "Call the bet"}}}
	suggestNext(t, bus, true)

	// Correcting the text makes the old suggestion useless.
	call(t, test, http.MethodPut, url, map[string]string{"content": "call the vet and the bank"}, http.StatusOK, nil)
	if sg := suggestionOf(t, test, item.ID); sg.Status != "pending" || len(sg.Items) != 0 {
		t.Errorf("expected the corrected text to be waiting, got %+v", sg)
	}
	suggester.reply = suggestionbus.Reply{Items: []suggestionbus.ReplyItem{{Kind: "task", Title: "Call the vet"}}}
	suggestNext(t, bus, true)
	if sg := suggestionOf(t, test, item.ID); sg.Status != "done" || sg.Items[0].Title != "Call the vet" {
		t.Errorf("unexpected suggestion after the correction: %+v", sg)
	}

	// Taking one thing out by hand leaves the rest to be read, without that one.
	call(t, test, http.MethodPost, url+"/file", rawinputapp.FileRequest{Kind: "task", Title: "Ring the vet", Keep: true}, http.StatusOK, nil)
	suggestNext(t, bus, true)
	if !strings.Contains(suggester.prompt, "alreadyFiledFromThisCapture\": [\n  \"Ring the vet\"") {
		t.Error("expected the prompt to say what was filed already")
	}

	// By request.
	call(t, test, http.MethodPost, url+"/suggest", nil, http.StatusOK, &item)
	if item.Suggestion.Status != "pending" {
		t.Errorf("expected the item to be read again, got %+v", item.Suggestion)
	}
	suggestNext(t, bus, true)

	// Items that have left the inbox aren't read.
	call(t, test, http.MethodPost, url+"/suggest", nil, http.StatusOK, nil)
	call(t, test, http.MethodPost, url+"/discard", nil, http.StatusOK, nil)
	if sg := suggestionOf(t, test, item.ID); sg != nil {
		t.Errorf("expected no suggestion outside the inbox, got %+v", sg)
	}
	suggestNext(t, bus, false)
}

func Test_SuggestionFailures(t *testing.T) {
	t.Parallel()

	test, bus, suggester := newSuggestionTest(t, "Test_SuggestionFailures")
	ctx := context.Background()

	first := capture(t, test, "first")
	second := capture(t, test, "second")

	// A failure waits for its next try and lets the others go first.
	suggester.err = errors.New("sidecar is down")
	if more, err := bus.SuggestNext(ctx); more || err == nil {
		t.Fatalf("expected an error, got %v, %v", more, err)
	}
	suggester.err = nil
	suggestNext(t, bus, true)
	suggestNext(t, bus, false)
	if got := suggestionOf(t, test, second.ID).Status; got != "pending" {
		t.Errorf("expected the failed item to be waiting, got %s", got)
	}
	if got := suggestionOf(t, test, first.ID); got.Status != "done" || got.Items == nil {
		t.Errorf("expected the other item to be read, with an empty list, got %+v", got)
	}

	// It gives up in the end, and can be asked again.
	suggester.err = errors.New("sidecar is down")
	for range 9 {
		if _, err := test.DB.DB.ExecContext(ctx, `UPDATE suggestions SET next_attempt_at = NOW() WHERE status = 'pending'`); err != nil {
			t.Fatal(err)
		}
		if _, err := bus.SuggestNext(ctx); err == nil {
			t.Fatal("expected an error")
		}
	}
	if got := suggestionOf(t, test, second.ID).Status; got != "failed" {
		t.Errorf("expected the item to have failed, got %s", got)
	}
	suggester.err = nil
	suggestNext(t, bus, false)
	call(t, test, http.MethodPost, "/api/v1/raw-inputs/"+second.ID+"/suggest", nil, http.StatusOK, nil)
	suggestNext(t, bus, true)
}

func Test_SuggestionsOff(t *testing.T) {
	t.Parallel()

	test := apitest.New(t, "Test_SuggestionsOff", func(cfg *mux.Config) { cfg.Automation = false })

	var item rawinputapp.RawInput
	call(t, test, http.MethodPost, "/api/v1/raw-inputs", map[string]string{"content": "hello"}, http.StatusOK, &item)
	if item.Suggestion != nil {
		t.Errorf("expected no suggestion, got %+v", item.Suggestion)
	}
	call(t, test, http.MethodPost, "/api/v1/raw-inputs/"+item.ID+"/suggest", nil, http.StatusBadRequest, nil)
}
