package db

import (
	"strings"
	"testing"
)

// 000255 splits the worktree injectable by commit ownership: delegate workers
// (workspace-delegate-worktree) never commit; ticket-workflow worktrees
// (workspace-worktree) commit per their prompt and nrflo merges the branch.
func TestMigration255_WorkspaceDelegateWorktree(t *testing.T) {
	pool, err := newMigratedTestPool(t)
	if err != nil {
		t.Fatalf("NewPoolPath: %v", err)
	}
	t.Cleanup(func() { pool.Close() })

	read := func(id string) (string, string, int) {
		var tpl, def string
		var ro int
		if err := pool.QueryRow(
			`SELECT template, default_template, readonly FROM default_templates WHERE id = ? AND type = 'injectable'`, id,
		).Scan(&tpl, &def, &ro); err != nil {
			t.Fatalf("SELECT %s: %v", id, err)
		}
		return tpl, def, ro
	}

	delegate, delegateDef, ro := read("workspace-delegate-worktree")
	if delegate != delegateDef || ro != 1 {
		t.Errorf("delegate injectable: readonly=%d, template==default %v", ro, delegate == delegateDef)
	}
	if !strings.Contains(delegate, "Never run `git commit`") || !strings.Contains(delegate, "${WORK_ROOT}") {
		t.Errorf("delegate injectable missing no-commit rule or WORK_ROOT; got %q", delegate)
	}

	worktree, worktreeDef, _ := read("workspace-worktree")
	if worktree != worktreeDef {
		t.Error("workspace-worktree template != default_template")
	}
	if strings.Contains(worktree, "Never run `git commit`") {
		t.Errorf("workspace-worktree must not forbid commits; got %q", worktree)
	}
	if !strings.Contains(worktree, "Never create or switch branches.\n- Commit on the current branch") {
		t.Errorf("workspace-worktree missing commit bullet after branch bullet; got %q", worktree)
	}
}
