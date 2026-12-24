package integration

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// TestMigration257MigratesToOpus56Sonnet56GPT62 exercises migration 000257:
// new catalog rows, the native-1M cli_context correction, price drift fixes,
// the "[1m]" twin removal, and the reference rewrite, which leaves explicit
// older pins alone.
func TestMigration257MigratesToOpus56Sonnet56GPT62(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "migrate257.db"))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { sqlDB.Close() })

	m := buildMigrator(t, sqlDB)
	migrateTo(t, m, 256)

	now := "2026-12-01T00:00:00Z"
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := sqlDB.Exec(q, args...); err != nil {
			t.Fatalf("exec %q: %v", q, err)
		}
	}
	mustExec(`INSERT INTO projects (id, name, root_path, created_at, updated_at) VALUES ('p', 'p', '/tmp', ?, ?)`, now, now)
	mustExec(`INSERT INTO workflows (id, project_id, description, observer_model, created_at, updated_at)
		 VALUES ('wf', 'p', 'd', 'opus-5-5-1m', ?, ?)`, now, now)
	mustExec(`INSERT OR REPLACE INTO config (project_id, key, value) VALUES ('', 'observer_model', 'sonnet-5-5')`)
	for _, a := range [][3]string{
		{"builder", "opus-5-5", ""}, {"planner", "opus-5-5-1m", "sonnet-5-5"}, {"deep", "fable-5-1", "gpt-6-astra"},
		{"codex", "gpt-6-sol", "gpt-6.1-sol"}, {"pinned", "sonnet-5", "haiku-5-5"},
		{"twin", "opus-4-8-1m", "opus-4-7-1m"}, {"twin5", "opus-5-1m", "opus-4-6-1m"},
	} {
		mustExec(`INSERT INTO agent_definitions (id, project_id, workflow_id, model, timeout, prompt, low_consumption_model, layer, created_at, updated_at)
			 VALUES (?, 'p', 'wf', ?, 60, 'p', ?, 0, ?, ?)`, a[0], a[1], a[2], now, now)
	}
	mustExec(`INSERT INTO system_agent_definitions (id, role, model, timeout, prompt, created_at, updated_at)
		 VALUES ('sys', 'sys', 'gpt-6-sol', 60, 'p', ?, ?)`, now, now)

	migrateTo(t, m, 257)

	for id, want := range map[string]string{
		"builder": "opus-5-6|", "planner": "opus-5-6|sonnet-5-6", "deep": "fable-5-2|gpt-6.3-astra",
		"codex": "gpt-6.2-sol|gpt-6.2-sol", "pinned": "sonnet-5|haiku-5-5",
		"twin": "opus-4-8|opus-4-7", "twin5": "opus-5|opus-4-6-1m",
	} {
		assertScalarSQL(t, sqlDB, `SELECT model || '|' || low_consumption_model FROM agent_definitions WHERE id = '`+id+`'`, want)
	}
	assertScalarSQL(t, sqlDB, `SELECT model FROM system_agent_definitions WHERE id = 'sys'`, "gpt-6.2-sol")
	assertScalarSQL(t, sqlDB, `SELECT observer_model FROM workflows WHERE id = 'wf'`, "opus-5-6")
	assertScalarSQL(t, sqlDB, `SELECT value FROM config WHERE project_id = '' AND key = 'observer_model'`, "sonnet-5-6")
	assertScalarSQL(t, sqlDB,
		`SELECT group_concat(tier || ':' || model_id, ',') FROM (
		   SELECT tier, model_id FROM tier_models WHERE provider IN ('anthropic', 'openai') AND execution_mode = 'cli_interactive' ORDER BY tier, position)`,
		"1:haiku-5-5,1:gpt-6-luna,2:sonnet-5-6,2:gpt-6.2-sol,3:sonnet-5-6,3:gpt-6.2-sol,4:sonnet-5-6,4:gpt-6.2-sol,5:opus-5-6,5:gpt-6.2-sol")

	for id, want := range map[string]string{
		"fable-5-2":     "8.0|40.0|10.0|0.2|1000000",
		"opus-5-6":      "4.0|20.0|5.0|0.2|1000000",
		"sonnet-5-6":    "2.0|10.0|2.5|0.1|1000000",
		"gpt-6.3-astra": "8.0|40.0|10.0|0.4|272000",
		"gpt-6.2-sol":   "2.0|10.0|2.5|0.1|500000",
		"gpt-6.1-terra": "1.0|5.0|1.25|0.05|500000",
		"gpt-5.6-sol":   "5.0|30.0|6.25|0.5|272000",
		"gpt-5.4-mini":  "0.75|4.5|0.9375|0.075|200000",
		"opus-5-5":      "4.0|20.0|5.0|0.2|1000000",
	} {
		assertScalarSQL(t, sqlDB, `SELECT price_in || '|' || price_out || '|' || price_cache_write || '|' || price_cache_read || '|' || cli_context
			FROM models WHERE enabled = 1 AND id = '`+id+`'`, want)
	}
	assertScalarSQL(t, sqlDB, `SELECT cli_context FROM models WHERE id = 'opus-4-6'`, "200000")
	assertScalarSQL(t, sqlDB, `SELECT group_concat(id) FROM models WHERE cli_model LIKE '%[1m]'`, "opus-4-6-1m")
}
