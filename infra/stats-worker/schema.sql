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
