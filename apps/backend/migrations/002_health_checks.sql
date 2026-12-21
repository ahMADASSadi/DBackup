CREATE TABLE health_checks (
  id TEXT PRIMARY KEY,
  source_id TEXT NOT NULL REFERENCES sources(id) ON DELETE CASCADE,
  status TEXT NOT NULL CHECK (status IN ('ok', 'failed')),
  latency_ms INTEGER NOT NULL DEFAULT 0,
  error_summary TEXT NOT NULL DEFAULT '',
  trigger TEXT NOT NULL CHECK (trigger IN ('manual', 'schedule')),
  checked_at TEXT NOT NULL
);

CREATE INDEX idx_health_checks_checked ON health_checks(checked_at DESC);
CREATE INDEX idx_health_checks_source ON health_checks(source_id, checked_at DESC);
