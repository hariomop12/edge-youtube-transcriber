DROP TABLE IF EXISTS jobs;
CREATE TABLE IF NOT EXISTS jobs (
  id TEXT PRIMARY KEY,
  youtube_url TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending',
  language TEXT DEFAULT NULL,
  duration_sec INTEGER DEFAULT NULL,
  transcript_key TEXT DEFAULT NULL,
  error TEXT DEFAULT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE INDEX idx_jobs_status ON jobs(status);
CREATE INDEX idx_jobs_created_at ON jobs(created_at);
