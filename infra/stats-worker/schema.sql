CREATE TABLE IF NOT EXISTS installs (
  id TEXT PRIMARY KEY,
  version TEXT NOT NULL,
  arch TEXT NOT NULL,
  channel TEXT NOT NULL DEFAULT 'stable',
  windows_build TEXT NOT NULL DEFAULT '',
  country TEXT NOT NULL DEFAULT '',
  first_seen TEXT NOT NULL,
  last_seen TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_installs_last_seen ON installs (last_seen);
CREATE INDEX IF NOT EXISTS idx_installs_version ON installs (version);
CREATE INDEX IF NOT EXISTS idx_installs_country ON installs (country);

CREATE TABLE IF NOT EXISTS feedback (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  kind TEXT NOT NULL,
  category TEXT NOT NULL DEFAULT 'general',
  title TEXT NOT NULL,
  description TEXT NOT NULL,
  extra TEXT NOT NULL DEFAULT '',
  diagnostics_json TEXT NOT NULL DEFAULT '',
  screenshot_key TEXT NOT NULL DEFAULT '',
  app_version TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'new',
  github_issue_number INTEGER,
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_feedback_created_at ON feedback (created_at);
CREATE INDEX IF NOT EXISTS idx_feedback_kind ON feedback (kind);
CREATE INDEX IF NOT EXISTS idx_feedback_status ON feedback (status);

CREATE TABLE IF NOT EXISTS feedback_rate_limits (
  bucket_key TEXT PRIMARY KEY,
  day TEXT NOT NULL,
  count INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_feedback_rate_limits_day ON feedback_rate_limits (day);
