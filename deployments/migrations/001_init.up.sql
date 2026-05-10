-- attempt-service: core persistence + transactional outbox

CREATE TYPE activity_type AS ENUM (
  'quiz',
  'simulator'
);

CREATE TYPE attempt_status AS ENUM (
  'created',
  'in_progress',
  'submitted',
  'abandoned',
  'expired'
);

CREATE TABLE attempts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  session_id UUID NOT NULL,
  user_id TEXT NOT NULL,
  activity_id TEXT NOT NULL,
  activity_type activity_type NOT NULL,
  attempt_number INTEGER NOT NULL,
  max_attempts INTEGER NOT NULL CHECK (max_attempts > 0),
  status attempt_status NOT NULL,
  idempotency_key TEXT,
  metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
  started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ,
  completed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT chk_attempts_attempt_number_positive CHECK (attempt_number > 0)
);

-- Idempotency: one logical create per (session, activity, key) when key is set.
CREATE UNIQUE INDEX idx_attempts_idempotency
  ON attempts (session_id, activity_id, idempotency_key)
  WHERE idempotency_key IS NOT NULL AND btrim(idempotency_key) <> '';

CREATE INDEX idx_attempts_session_activity ON attempts (session_id, activity_id);
CREATE INDEX idx_attempts_session_user ON attempts (session_id, user_id);

CREATE TABLE attempt_submissions (
  attempt_id UUID PRIMARY KEY REFERENCES attempts(id) ON DELETE CASCADE,
  answers JSONB NOT NULL,
  raw_score DOUBLE PRECISION,
  validation_errors JSONB,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE outbox (
  id BIGSERIAL PRIMARY KEY,
  aggregate_id UUID NOT NULL,
  event_type TEXT NOT NULL,
  payload JSONB NOT NULL,
  headers JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  published_at TIMESTAMPTZ
);

CREATE INDEX idx_outbox_unpublished
  ON outbox (id)
  WHERE published_at IS NULL;
