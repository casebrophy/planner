package embeddingbus_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/casebrophy/planner/business/domain/embeddingbus"
	"github.com/casebrophy/planner/business/domain/embeddingbus/stores/embeddingdb"
	"github.com/casebrophy/planner/business/domain/notebus"
	"github.com/casebrophy/planner/business/domain/taskbus"
	"github.com/casebrophy/planner/business/sdk/dbtest"
	"github.com/casebrophy/planner/business/types/taskenergy"
	"github.com/casebrophy/planner/business/types/taskpriority"
	"github.com/casebrophy/planner/business/types/taskstatus"
)

// fakeEmbedder gives every text the same vector, and refuses text holding "poison".
type fakeEmbedder struct {
	texts []string
}

func (f *fakeEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	if strings.Contains(texts[0], "poison") {
		return nil, errors.New("model refused")
	}
	f.texts = append(f.texts, texts[0])
	vec := make([]float32, 1024)
	vec[0] = 1
	return [][]float32{vec}, nil
}

func (f *fakeEmbedder) Dimensions() int { return 1024 }

func newTask(t *testing.T, db *dbtest.Database, title string, description string) taskbus.Task {
	t.Helper()

	task, err := db.BusDomain.Task.Create(context.Background(), taskbus.NewTask{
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

func stored(t *testing.T, db *dbtest.Database) []string {
	t.Helper()

	var contents []string
	if err := db.DB.Select(&contents, "SELECT content FROM embeddings ORDER BY content"); err != nil {
		t.Fatal(err)
	}
	return contents
}

// drain indexes until there is nothing left, and returns how many were indexed.
func drain(t *testing.T, bus *embeddingbus.Business) int {
	t.Helper()

	for n := range 20 {
		more, err := bus.IndexNext(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !more {
			return n
		}
	}
	t.Fatal("indexing did not terminate")
	return 0
}

func TestEmbedAndStoreReplaces(t *testing.T) {
	db := dbtest.New(t, "embedding_replace")
	bus := embeddingbus.NewBusiness(db.Log, embeddingdb.NewStore(db.Log, db.DB), &fakeEmbedder{})
	task := newTask(t, db, "Fix boiler", "")

	for _, content := range []string{"Fix boiler", "Fix the boiler"} {
		if err := bus.EmbedAndStore(context.Background(), "task", task.ID, content); err != nil {
			t.Fatal(err)
		}
	}

	if got := stored(t, db); len(got) != 1 || got[0] != "Fix the boiler" {
		t.Fatalf("expected only the newest text, got %q", got)
	}
}

func TestIndexNext(t *testing.T) {
	ctx := context.Background()
	db := dbtest.New(t, "embedding_index")
	embedder := &fakeEmbedder{}
	bus := embeddingbus.NewBusiness(db.Log, embeddingdb.NewStore(db.Log, db.DB), embedder)

	task := newTask(t, db, "Fix boiler", "It drips")
	bare := newTask(t, db, "Paint fence", "")
	note, err := db.BusDomain.Note.Create(ctx, notebus.NewNote{Content: "Plumber said Tuesday", Source: "manual"})
	if err != nil {
		t.Fatal(err)
	}

	if n := drain(t, bus); n != 3 {
		t.Fatalf("expected 3 indexed, got %d", n)
	}

	// What the job builds must be what the handlers build, or they undo each other.
	for _, content := range []string{
		embeddingbus.TaskContent(task.Title, task.Description),
		embeddingbus.TaskContent(bare.Title, bare.Description),
		note.Content,
	} {
		if !strings.Contains(strings.Join(embedder.texts, "|"), content) {
			t.Errorf("%q was not embedded, got %q", content, embedder.texts)
		}
	}

	title := "Replace boiler"
	if _, err := db.BusDomain.Task.Update(ctx, task, taskbus.UpdateTask{Title: &title}); err != nil {
		t.Fatal(err)
	}
	if n := drain(t, bus); n != 1 {
		t.Fatalf("expected only the changed task, got %d", n)
	}
	if got := stored(t, db); len(got) != 3 || got[2] != "Replace boiler\nIt drips" {
		t.Fatalf("expected the old text to be replaced, got %q", got)
	}
}

func TestIndexNextSkipsFailing(t *testing.T) {
	db := dbtest.New(t, "embedding_failing")
	bus := embeddingbus.NewBusiness(db.Log, embeddingdb.NewStore(db.Log, db.DB), &fakeEmbedder{})

	newTask(t, db, "Good", "")
	// Newest, so it is tried first.
	newTask(t, db, "poison", "")

	if _, err := bus.IndexNext(context.Background()); err == nil {
		t.Fatal("expected the failure to be returned")
	}
	if n := drain(t, bus); n != 1 {
		t.Fatalf("expected the other task to be indexed, got %d", n)
	}
}

func TestIndexNextWithoutEmbedder(t *testing.T) {
	db := dbtest.New(t, "embedding_none")
	bus := embeddingbus.NewBusiness(db.Log, embeddingdb.NewStore(db.Log, db.DB), nil)
	newTask(t, db, "Fix boiler", "")

	if n := drain(t, bus); n != 0 {
		t.Fatalf("expected nothing indexed, got %d", n)
	}
}

func TestSearchLeavesOutDeleted(t *testing.T) {
	ctx := context.Background()
	db := dbtest.New(t, "embedding_deleted")
	bus := embeddingbus.NewBusiness(db.Log, embeddingdb.NewStore(db.Log, db.DB), &fakeEmbedder{})

	task := newTask(t, db, "Fix boiler", "")
	drain(t, bus)
	if err := db.BusDomain.Task.Delete(ctx, task); err != nil {
		t.Fatal(err)
	}

	results, err := bus.Search(ctx, "boiler", nil, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Fatalf("expected no results, got %v", results)
	}
}
