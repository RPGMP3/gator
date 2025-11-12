-- +goose Up
-- Enable pgcrypto so we can use gen_random_uuid()
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  name TEXT NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE IF EXISTS users;

-- name: GetUsers :many
SELECT * FROM users
ORDER BY name;


