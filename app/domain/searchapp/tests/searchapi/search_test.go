package searchapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/casebrophy/planner/app/domain/searchapp"
	"github.com/casebrophy/planner/app/sdk/apitest"
	"github.com/casebrophy/planner/app/sdk/errs"
	"github.com/casebrophy/planner/app/sdk/mux"
	"github.com/casebrophy/planner/business/domain/embeddingbus"
	"github.com/casebrophy/planner/business/domain/embeddingbus/stores/embeddingdb"
	"github.com/casebrophy/planner/business/domain/notebus"
	"github.com/casebrophy/planner/business/domain/searchbus"
	"github.com/casebrophy/planner/business/domain/taskbus"
	"github.com/casebrophy/planner/business/types/taskenergy"
	"github.com/casebrophy/planner/business/types/taskpriority"
	"github.com/casebrophy/planner/business/types/taskstatus"
)

// fakeEmbedder places text by topic, so that words can match without being shared.
type fakeEmbedder struct {
	err error
}

func (f *fakeEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	if f.err != nil {
		return nil, f.err
	}

	text := strings.ToLower(texts[0])
	vec := make([]float32, 1024)
	for dim, words := range [][]string{
		{"boiler", "heating", "radiator"},
		{"garden", "lawn"},
		{"repair", "broken"},
	} {
		for _, w := range words {
			if strings.Contains(text, w) {
				vec[dim] = 1
			}
		}
	}
	// Text on no topic is unlike all the others.
	if vec[0]+vec[1]+vec[2] == 0 {
		vec[1023] = 1
	}
	return [][]float32{vec}, nil
}

func (f *fakeEmbedder) Dimensions() int { return 1024 }

type fakeAnswerer struct {
	reply   searchbus.Reply
	err     error
	prompts []string
}

func (f *fakeAnswerer) Answer(_ context.Context, prompt string) (searchbus.Reply, error) {
	f.prompts = append(f.prompts, prompt)
	return f.reply, f.err
}

type suite struct {
	test     *apitest.Test
	bus      *embeddingbus.Business
	embedder *fakeEmbedder
	answerer *fakeAnswerer
}

func newSuite(t *testing.T, name string) *suite {
	t.Helper()

	s := &suite{embedder: &fakeEmbedder{}, answerer: &fakeAnswerer{}}
	s.test = apitest.New(t, name, func(cfg *mux.Config) {
		s.bus = embeddingbus.NewBusiness(cfg.Log, embeddingdb.NewStore(cfg.Log, cfg.DB), s.embedder)
		cfg.EmbeddingBus = s.bus
		cfg.Answerer = s.answerer
	})
	return s
}

func (s *suite) task(t *testing.T, title string, description string) taskbus.Task {
	t.Helper()

	task, err := s.test.DB.BusDomain.Task.Create(context.Background(), taskbus.NewTask{
		Title:       title,
		Description: description,
		Status:      taskstatus.Open,
		Priority:    taskpriority.Medium,
		Energy:      taskenergy.Medium,
	})
	if err != nil {
		t.Fatal(err)
	}
	return task
}

func (s *suite) note(t *testing.T, content string) notebus.Note {
	t.Helper()

	note, err := s.test.DB.BusDomain.Note.Create(context.Background(), notebus.NewNote{Content: content, Source: "manual"})
	if err != nil {
		t.Fatal(err)
	}
	return note
}

func (s *suite) index(t *testing.T) {
	t.Helper()

	for {
		more, err := s.bus.IndexNext(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !more {
			return
		}
	}
}

func (s *suite) call(t *testing.T, method string, url string, body string, status int, dest any) {
	t.Helper()

	r := httptest.NewRequest(method, url, strings.NewReader(body))
	r.Header.Set("X-API-Key", apitest.TestAPIKey)
	w := httptest.NewRecorder()
	s.test.ServeHTTP(w, r)

	if w.Code != status {
		t.Fatalf("%s %s: expected status %d, got %d: %s", method, url, status, w.Code, w.Body.String())
	}
	if dest != nil {
		if err := json.Unmarshal(w.Body.Bytes(), dest); err != nil {
			t.Fatal(err)
		}
	}
}

func (s *suite) related(t *testing.T, q string) []searchapp.Item {
	t.Helper()

	var resp searchapp.Related
	s.call(t, http.MethodGet, "/api/v1/search/related?q="+url.QueryEscape(q), "", http.StatusOK, &resp)
	if resp.Items == nil {
		t.Fatal("expected a list, got null")
	}
	return resp.Items
}

func (s *suite) ask(t *testing.T, question string, status int, dest any) {
	t.Helper()

	body, err := json.Marshal(searchapp.Question{Question: question})
	if err != nil {
		t.Fatal(err)
	}
	s.call(t, http.MethodPost, "/api/v1/search/ask", string(body), status, dest)
}

func ids(items []searchapp.Item) string {
	var list []string
	for _, item := range items {
		list = append(list, item.ID)
	}
	return strings.Join(list, ",")
}

func TestRelated(t *testing.T) {
	ctx := context.Background()
	s := newSuite(t, "search_related")

	close := s.task(t, "Bleed the radiator", "")
	partial := s.note(t, "Heating repair visit\nFriday")
	s.task(t, "Mow the lawn", "")
	gone := s.task(t, "Old heating quote", "")
	s.index(t)

	if err := s.test.DB.BusDomain.Task.Delete(ctx, gone); err != nil {
		t.Fatal(err)
	}
	archived := true
	if _, err := s.test.DB.BusDomain.Note.Update(ctx, partial, notebus.UpdateNote{Archived: &archived}); err != nil {
		t.Fatal(err)
	}

	items := s.related(t, "boiler")
	if want := close.ID.String() + "," + partial.ID.String(); ids(items) != want {
		t.Fatalf("expected %s, got %+v", want, items)
	}
	if items[0].Kind != "task" || items[0].Title != "Bleed the radiator" || items[0].Archived {
		t.Errorf("unexpected task %+v", items[0])
	}
	if items[1].Kind != "note" || items[1].Title != "Heating repair visit" || !items[1].Archived {
		t.Errorf("unexpected note %+v", items[1])
	}
	if items[0].Similarity <= items[1].Similarity || items[1].Similarity < searchbus.MinSimilarity {
		t.Errorf("unexpected similarities %v, %v", items[0].Similarity, items[1].Similarity)
	}

	var limited searchapp.Related
	s.call(t, http.MethodGet, "/api/v1/search/related?q=boiler&limit=1", "", http.StatusOK, &limited)
	if len(limited.Items) != 1 {
		t.Errorf("expected the limit to apply, got %d", len(limited.Items))
	}
	s.call(t, http.MethodGet, "/api/v1/search/related?q=", "", http.StatusBadRequest, nil)

	s.embedder.err = errors.New("ollama is down")
	if items := s.related(t, "boiler"); len(items) != 0 {
		t.Errorf("expected nothing while the embedder is down, got %+v", items)
	}
}

func TestRelatedWithoutEmbedder(t *testing.T) {
	test := apitest.New(t, "search_no_embedder")
	s := &suite{test: test}
	s.task(t, "Fix boiler", "")

	if items := s.related(t, "boiler"); len(items) != 0 {
		t.Fatalf("expected nothing, got %+v", items)
	}

	// There is something to answer from and nothing to answer with.
	var resp errs.Error
	s.ask(t, "what about the boiler?", http.StatusServiceUnavailable, &resp)
	if resp.Code != errs.Unavailable {
		t.Fatalf("unexpected code %d", resp.Code)
	}
}

func TestAsk(t *testing.T) {
	s := newSuite(t, "search_ask")

	byMeaning := s.task(t, "Bleed the radiator", "")
	s.index(t)
	// Not indexed, so only the words can find it.
	byWord := s.note(t, "The plumber said the valve is worn. Call 555-123-4567.")
	s.note(t, "Buy milk")

	s.answerer.reply = searchbus.Reply{Answer: "The valve is worn. Call [PHONE-1].", Found: true, Used: []int{9, 2, 0, 2}}

	var answer searchapp.Answer
	s.ask(t, "What did the plumber say about the boiler?", http.StatusOK, &answer)

	if answer.Answer != "The valve is worn. Call 555-123-4567." || !answer.Found {
		t.Fatalf("unexpected answer %+v", answer)
	}
	if ids(answer.Sources) != byWord.ID.String() {
		t.Fatalf("expected the second item only, got %+v", answer.Sources)
	}

	prompt := s.answerer.prompts[0]
	for _, want := range []string{byMeaning.Title, "valve is worn", "[PHONE-"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	for _, unwanted := range []string{"Buy milk", "555-123-4567"} {
		if strings.Contains(prompt, unwanted) {
			t.Errorf("prompt holds %q", unwanted)
		}
	}

	// With the embedder down the words still find things.
	s.embedder.err = errors.New("ollama is down")
	s.answerer.reply.Used = []int{1}
	s.ask(t, "plumber?", http.StatusOK, &answer)
	if ids(answer.Sources) != byWord.ID.String() {
		t.Fatalf("expected the note, got %+v", answer.Sources)
	}
}

func TestAskNothingFound(t *testing.T) {
	s := newSuite(t, "search_ask_nothing")
	s.task(t, "Mow the lawn", "")
	s.index(t)

	var answer searchapp.Answer
	s.ask(t, "where is my passport?", http.StatusOK, &answer)

	if answer.Found || answer.Answer == "" || answer.Sources == nil || len(answer.Sources) != 0 {
		t.Fatalf("unexpected answer %+v", answer)
	}
	if len(s.answerer.prompts) != 0 {
		t.Fatal("expected no call to the model")
	}

	s.ask(t, "  ", http.StatusBadRequest, nil)
	s.ask(t, strings.Repeat("a", 501), http.StatusBadRequest, nil)
}

func TestAskAnsweringFails(t *testing.T) {
	s := newSuite(t, "search_ask_fails")
	s.task(t, "Fix boiler", "")
	s.answerer.err = errors.New("sidecar returned 500")

	var resp errs.Error
	s.ask(t, "what about the boiler?", http.StatusServiceUnavailable, &resp)

	if resp.Code != errs.Unavailable || strings.Contains(resp.Message, "sidecar") {
		t.Fatalf("unexpected error %+v", resp)
	}
}
