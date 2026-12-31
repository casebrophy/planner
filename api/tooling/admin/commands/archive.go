package commands

import (
	"context"
	"flag"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/casebrophy/planner/foundation/logger"
)

// ArchiveCMD implements the archive admin command. It hides every current task and
// note from the lists without deleting them. They stay searchable, and --undo brings
// them all back.
type ArchiveCMD struct {
	dryRun bool
	undo   bool
}

// Run executes the archive command.
func (cmd *ArchiveCMD) Run(
	ctx context.Context,
	log *logger.Logger,
	db *sqlx.DB,
	args []string,
) error {
	fs := flag.NewFlagSet("archive", flag.ContinueOnError)
	fs.BoolVar(&cmd.dryRun, "dry-run", false, "count the rows but do not modify DB")
	fs.BoolVar(&cmd.undo, "undo", false, "bring back everything that is archived")

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	set, where := "NOW()", "archived_at IS NULL"
	if cmd.undo {
		set, where = "NULL", "archived_at IS NOT NULL"
	}

	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, table := range []string{"tasks", "notes"} {
		res, err := tx.ExecContext(ctx, fmt.Sprintf("UPDATE %s SET archived_at = %s WHERE %s", table, set, where))
		if err != nil {
			return fmt.Errorf("update %s: %w", table, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("rows affected %s: %w", table, err)
		}
		log.Info(ctx, "archive", "table", table, "rows", n, "undo", cmd.undo, "dry_run", cmd.dryRun)
	}

	// A dry run counts by doing the update and letting the rollback undo it.
	if cmd.dryRun {
		return nil
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}
