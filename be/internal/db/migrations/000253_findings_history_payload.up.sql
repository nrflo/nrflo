-- findings_history stores the written payload (add: full value, append: appended
-- items, delete: NULL) instead of before/after snapshots, which grew
-- quadratically for repeatedly-appended keys. Legacy append rows keep metadata only.
CREATE TABLE findings_history_new (
    id           TEXT NOT NULL PRIMARY KEY,
    finding_id   TEXT REFERENCES findings(id) ON DELETE SET NULL,
    scope        TEXT NOT NULL,
    scope_id     TEXT NOT NULL,
    key          TEXT NOT NULL,
    operation    TEXT NOT NULL CHECK(operation IN ('add','append','delete')),
    payload      TEXT,
    actor_id     TEXT,
    actor_source TEXT,
    created_at   TEXT NOT NULL
);

INSERT INTO findings_history_new
    (id, finding_id, scope, scope_id, key, operation, payload, actor_id, actor_source, created_at)
SELECT id, finding_id, scope, scope_id, key, operation,
       CASE WHEN operation = 'add' THEN new_value END,
       actor_id, actor_source, created_at
FROM findings_history;

DROP TABLE findings_history;
ALTER TABLE findings_history_new RENAME TO findings_history;

CREATE INDEX idx_findings_history_scope ON findings_history(scope, scope_id, created_at DESC);
CREATE INDEX idx_findings_history_key   ON findings_history(scope, scope_id, key, created_at DESC);
