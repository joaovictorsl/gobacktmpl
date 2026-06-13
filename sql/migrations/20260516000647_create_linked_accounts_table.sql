-- +goose Up
CREATE TABLE IF NOT EXISTS linked_accounts (
  user_id UUID NOT NULL,
  provider VARCHAR(20) NOT NULL,
  provider_user_id TEXT NOT NULL,
  created_at TIMESTAMPTZ DEFAULT NOW() NOT NULL,
  UNIQUE (provider, provider_user_id),
  PRIMARY KEY (user_id, provider),
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS linked_accounts;
