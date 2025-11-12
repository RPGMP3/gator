-- feed_follows join table: many-to-many between users and feeds
CREATE TABLE IF NOT EXISTS feed_follows (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  feed_id UUID NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,

  UNIQUE (user_id, feed_id)
);

-- Reuse the existing set_updated_at() trigger function (created earlier).
-- If your project didn't create it, add that function once in a prior migration.
CREATE TRIGGER feed_follows_set_updated_at
BEFORE UPDATE ON feed_follows
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

