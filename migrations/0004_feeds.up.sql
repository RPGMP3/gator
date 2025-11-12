-- Enable UUIDs (pgcrypto is commonly used in this course)
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS feeds (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  name TEXT NOT NULL,
  url  TEXT NOT NULL UNIQUE,

  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE
);

-- Keep updated_at current
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS feeds_set_updated_at ON feeds;
CREATE TRIGGER feeds_set_updated_at
BEFORE UPDATE ON feeds
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

