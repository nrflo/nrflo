package db

import "testing"

func TestMigration256_DropsWSEventLog(t *testing.T) {
	pool, err := newMigratedTestPool(t)
	if err != nil {
		t.Fatalf("NewPoolPath: %v", err)
	}
	t.Cleanup(func() { pool.Close() })

	var n int
	if err := pool.QueryRow(`SELECT count(*) FROM sqlite_master WHERE name='ws_event_log'`).Scan(&n); err != nil {
		t.Fatalf("query sqlite_master: %v", err)
	}
	if n != 0 {
		t.Errorf("ws_event_log objects = %d, want 0", n)
	}
}
