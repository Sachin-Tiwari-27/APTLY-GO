-- migration: 001_init_schema.sql
-- Run with: psql $DATABASE_URL -f migrations/001_init_schema.sql

CREATE EXTENSION IF NOT EXISTS "pgcrypto";  -- provides gen_random_uuid()

-- ── users ────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS users (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email            TEXT UNIQUE NOT NULL,
    name             TEXT NOT NULL,
    password_hash    TEXT NOT NULL,
    learning_prefs   JSONB NOT NULL DEFAULT '{}',
    onboarding_done  BOOLEAN NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ── journeys ─────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS journeys (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    goal        TEXT NOT NULL,
    mode        TEXT NOT NULL CHECK (mode IN ('custom','teach_me')),
    status      TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','active','paused','completed')),
    theme       TEXT NOT NULL DEFAULT 'rainforest',
    plan_json   JSONB,                    -- raw AI plan for editing stage
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_journeys_user_id ON journeys(user_id);

-- ── nodes ────────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS nodes (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    journey_id     UUID NOT NULL REFERENCES journeys(id) ON DELETE CASCADE,
    type           TEXT NOT NULL CHECK (type IN ('topic','assessment','milestone','event','boss')),
    title          TEXT NOT NULL,
    status         TEXT NOT NULL DEFAULT 'locked'
                       CHECK (status IN ('locked','available','in_progress','completed','failed','skipped')),
    difficulty     TEXT NOT NULL DEFAULT 'medium'
                       CHECK (difficulty IN ('easy','medium','hard')),
    position_x     INTEGER NOT NULL DEFAULT 0,
    position_y     INTEGER NOT NULL DEFAULT 0,
    phase_id       TEXT,
    prerequisites  UUID[] NOT NULL DEFAULT '{}',
    rewards        JSONB NOT NULL DEFAULT '{"xp":50,"coins":10}',
    metadata       JSONB NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_nodes_journey_status ON nodes(journey_id, status);
CREATE INDEX IF NOT EXISTS idx_nodes_journey_id    ON nodes(journey_id);

-- ── daily_tasks ───────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS daily_tasks (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    journey_id      UUID NOT NULL REFERENCES journeys(id) ON DELETE CASCADE,
    node_id         UUID NOT NULL REFERENCES nodes(id)    ON DELETE CASCADE,
    scheduled_date  DATE NOT NULL,
    tasks           JSONB NOT NULL DEFAULT '{}',
    status          TEXT NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending','in_progress','completed','skipped')),
    completed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_daily_tasks_node_date ON daily_tasks(node_id, scheduled_date);
CREATE INDEX        IF NOT EXISTS idx_daily_tasks_journey_date ON daily_tasks(journey_id, scheduled_date);

-- ── assessments ───────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS assessments (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    journey_id    UUID NOT NULL REFERENCES journeys(id) ON DELETE CASCADE,
    node_id       UUID NOT NULL REFERENCES nodes(id)    ON DELETE CASCADE,
    type          TEXT NOT NULL CHECK (type IN ('daily','recall','weekly','monthly','surprise','custom')),
    questions     JSONB NOT NULL DEFAULT '[]',
    user_answers  JSONB,
    score         NUMERIC(5,2),
    ai_feedback   JSONB,
    attempt_count INTEGER NOT NULL DEFAULT 0,
    submitted_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_assessments_node ON assessments(node_id);

-- ── progress ──────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS progress (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    journey_id    UUID NOT NULL REFERENCES journeys(id) ON DELETE CASCADE,
    node_id       UUID NOT NULL REFERENCES nodes(id)    ON DELETE CASCADE,
    topic         TEXT NOT NULL,
    score         NUMERIC(5,2),
    attempt_count INTEGER NOT NULL DEFAULT 0,
    status        TEXT NOT NULL DEFAULT 'not_started'
                      CHECK (status IN ('not_started','in_progress','mastered','needs_review')),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_progress_node ON progress(node_id);

-- ── user_gamification ─────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS user_gamification (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE UNIQUE,
    xp_total         INTEGER NOT NULL DEFAULT 0,
    level            INTEGER NOT NULL DEFAULT 1,
    streak_days      INTEGER NOT NULL DEFAULT 0,
    longest_streak   INTEGER NOT NULL DEFAULT 0,
    coins            INTEGER NOT NULL DEFAULT 0,
    avatar           JSONB NOT NULL DEFAULT '{"vehicle":"tier_1","skin":"default","accessories":[]}',
    last_activity_at DATE,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ── ai_call_log (observability) ───────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS ai_call_log (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID REFERENCES users(id),
    task_type    TEXT NOT NULL,
    model        TEXT NOT NULL,
    prompt_hash  TEXT NOT NULL,
    latency_ms   INTEGER,
    input_tokens INTEGER,
    output_tokens INTEGER,
    cost_usd     NUMERIC(10,6),
    cache_hit    BOOLEAN NOT NULL DEFAULT FALSE,
    error        TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ai_log_user_date ON ai_call_log(user_id, created_at);
