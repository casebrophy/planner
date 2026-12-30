package commands

import (
	"context"
	"os"
	"testing"

	"github.com/casebrophy/planner/business/domain/notebus"
	"github.com/casebrophy/planner/business/domain/taskbus"
	"github.com/casebrophy/planner/business/sdk/dbtest"
	"github.com/casebrophy/planner/foundation/logger"
)

func TestArchive(t *testing.T) {
	t.Parallel()

	db := dbtest.New(t, "TestArchive")
	ctx := context.Background()
	log := logger.New(os.Stdout, logger.LevelError, "test")

	task, err := db.BusDomain.Task.Create(ctx, taskbus.NewTask{Title: "old errand"})
	if err != nil {
		t.Fatalf("creating task: %v", err)
	}
	if _, err := db.BusDomain.Note.Create(ctx, notebus.NewNote{Content: "old fact"}); err != nil {
		t.Fatalf("creating note: %v", err)
	}

	check := func(step string, want int) {
		t.Helper()
		tasks, err := db.BusDomain.Task.Count(ctx, taskbus.QueryFilter{})
		if err != nil {
			t.Fatalf("%s: counting tasks: %v", step, err)
		}
		notes, err := db.BusDomain.Note.Count(ctx, notebus.QueryFilter{})
		if err != nil {
			t.Fatalf("%s: counting notes: %v", step, err)
		}
		if tasks != want || notes != want {
			t.Fatalf("%s: expected %d visible of each, got %d tasks and %d notes", step, want, tasks, notes)
		}
	}
	run := func(args ...string) {
		t.Helper()
		if err := (&ArchiveCMD{}).Run(ctx, log, db.DB, args); err != nil {
			t.Fatalf("archive %v: %v", args, err)
		}
	}

	run("--dry-run")
	check("dry run", 1)

	run()
	check("archive", 0)

	// Archived items are still found by search.
	search := "ERRAND"
	found, err := db.BusDomain.Task.Count(ctx, taskbus.QueryFilter{Search: &search, IncludeArchived: true})
	if err != nil {
		t.Fatalf("searching: %v", err)
	}
	if found != 1 {
		t.Fatalf("expected the archived task in search, got %d", found)
	}

	// One item can be brought back on its own.
	task, err = db.BusDomain.Task.QueryByID(ctx, task.ID)
	if err != nil {
		t.Fatalf("querying task: %v", err)
	}
	if task.ArchivedAt == nil {
		t.Fatal("expected ArchivedAt to be set")
	}
	archived := false
	task, err = db.BusDomain.Task.Update(ctx, task, taskbus.UpdateTask{Archived: &archived})
	if err != nil {
		t.Fatalf("restoring task: %v", err)
	}
	if task.ArchivedAt != nil {
		t.Fatal("expected ArchivedAt to be cleared")
	}

	run("--undo")
	check("undo", 1)
}
