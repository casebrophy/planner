package rawinputapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/app/domain/rawinputapp"
	"github.com/casebrophy/planner/app/sdk/apitest"
	"github.com/casebrophy/planner/app/sdk/mux"
	"github.com/casebrophy/planner/app/sdk/query"
	"github.com/casebrophy/planner/business/domain/clarificationbus"
	"github.com/casebrophy/planner/business/domain/taskbus"
	"github.com/casebrophy/planner/business/sdk/page"
)

// call sends a request to the test server and decodes the response into dest.
func call(t *testing.T, test *apitest.Test, method string, url string, input any, status int, dest any) {
	t.Helper()

	var body bytes.Buffer
	if input != nil {
		if err := json.NewEncoder(&body).Encode(input); err != nil {
			t.Fatalf("encoding input: %s", err)
		}
	}

	r := httptest.NewRequest(method, url, &body)
	r.Header.Set("X-API-Key", apitest.TestAPIKey)
	w := httptest.NewRecorder()
	test.ServeHTTP(w, r)

	if w.Code != status {
		t.Fatalf("%s %s: expected status %d, got %d: %s", method, url, status, w.Code, w.Body.String())
	}
	if dest != nil {
		if err := json.Unmarshal(w.Body.Bytes(), dest); err != nil {
			t.Fatalf("decoding response: %s", err)
		}
	}
}

func inboxTotal(t *testing.T, test *apitest.Test) int {
	t.Helper()

	var got query.Result[rawinputapp.RawInput]
	call(t, test, http.MethodGet, "/api/v1/raw-inputs?status=inbox&page=1&rows=10", nil, http.StatusOK, &got)
	return got.Total
}

func Test_Inbox(t *testing.T) {
	t.Parallel()

	test := apitest.New(t, "Test_Inbox", func(cfg *mux.Config) { cfg.Automation = false })
	ctx := context.Background()

	const spoken = "um, call the vet and also the good vet is on Main Street"

	// A voice capture lands whole and nothing else is created from it.
	var voice struct {
		RawInputID string `json:"rawInputId"`
	}
	call(t, test, http.MethodPost, "/api/v1/ingest/voice", map[string]string{"text": spoken}, http.StatusOK, &voice)

	var item rawinputapp.RawInput
	call(t, test, http.MethodGet, "/api/v1/raw-inputs/"+voice.RawInputID, nil, http.StatusOK, &item)
	if item.Status != "inbox" || item.RawContent != spoken {
		t.Fatalf("expected the whole capture in the inbox, got %+v", item)
	}

	// Filing with keep creates the task and leaves the capture for the rest of it.
	file := "/api/v1/raw-inputs/" + item.ID + "/file"
	var task rawinputapp.FileResult
	call(t, test, http.MethodPost, file, rawinputapp.FileRequest{Kind: "task", Title: "Call the vet", Keep: true}, http.StatusOK, &task)
	if got := inboxTotal(t, test); got != 1 {
		t.Fatalf("expected the kept capture to stay in the inbox, got %d items", got)
	}

	// Filing without keep empties the inbox, and the note defaults to the full text.
	var note rawinputapp.FileResult
	call(t, test, http.MethodPost, file, rawinputapp.FileRequest{Kind: "note"}, http.StatusOK, &note)
	if got := inboxTotal(t, test); got != 0 {
		t.Fatalf("expected an empty inbox, got %d items", got)
	}
	savedNote, err := test.DB.BusDomain.Note.QueryByID(ctx, uuid.MustParse(note.ID))
	if err != nil {
		t.Fatalf("querying note: %s", err)
	}
	if savedNote.Content != spoken || savedNote.Source != "voice" {
		t.Fatalf("unexpected note: %+v", savedNote)
	}

	// A second attempt is refused and leaves no duplicate behind.
	call(t, test, http.MethodPost, file, rawinputapp.FileRequest{Kind: "task", Title: "Call the vet"}, http.StatusNotFound, nil)
	tasks, err := test.DB.BusDomain.Task.Count(ctx, taskbus.QueryFilter{})
	if err != nil {
		t.Fatalf("counting tasks: %s", err)
	}
	if tasks != 1 {
		t.Fatalf("expected 1 task, got %d", tasks)
	}
}

func Test_InboxDiscardRestore(t *testing.T) {
	t.Parallel()

	test := apitest.New(t, "Test_InboxDiscardRestore", func(cfg *mux.Config) { cfg.Automation = false })

	call(t, test, http.MethodPost, "/api/v1/raw-inputs", rawinputapp.NewCapture{Content: "  "}, http.StatusBadRequest, nil)

	var item rawinputapp.RawInput
	call(t, test, http.MethodPost, "/api/v1/raw-inputs", rawinputapp.NewCapture{Content: "typed thought"}, http.StatusOK, &item)

	url := "/api/v1/raw-inputs/" + item.ID
	call(t, test, http.MethodPost, url+"/file", rawinputapp.FileRequest{Kind: "task"}, http.StatusBadRequest, nil)
	call(t, test, http.MethodPost, url+"/file", rawinputapp.FileRequest{Kind: "event"}, http.StatusBadRequest, nil)
	call(t, test, http.MethodPost, url+"/restore", nil, http.StatusNotFound, nil)

	call(t, test, http.MethodPost, url+"/discard", nil, http.StatusOK, nil)
	if got := inboxTotal(t, test); got != 0 {
		t.Fatalf("expected an empty inbox after discard, got %d items", got)
	}

	call(t, test, http.MethodPost, url+"/restore", nil, http.StatusOK, nil)
	if got := inboxTotal(t, test); got != 1 {
		t.Fatalf("expected the item back after restore, got %d items", got)
	}
}

// With automation off, closing a project must not queue debrief questions.
func Test_NoFollowUpsWhenAutomationOff(t *testing.T) {
	t.Parallel()

	test := apitest.New(t, "Test_NoFollowUpsWhenAutomationOff", func(cfg *mux.Config) { cfg.Automation = false })

	var project struct {
		ID string `json:"id"`
	}
	call(t, test, http.MethodPost, "/api/v1/contexts", map[string]string{"title": "Shed", "kind": "project"}, http.StatusOK, &project)
	call(t, test, http.MethodPut, "/api/v1/contexts/"+project.ID, map[string]string{"status": "closed"}, http.StatusOK, nil)

	items, err := test.DB.BusDomain.Clarification.Query(context.Background(), clarificationbus.QueryFilter{}, clarificationbus.DefaultOrderBy, page.New(1, 10))
	if err != nil {
		t.Fatalf("querying clarifications: %s", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected no follow-up questions, got %d", len(items))
	}
}
