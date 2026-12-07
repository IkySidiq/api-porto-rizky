-- Migration: Create work_experiences table (PostgreSQL, UTC+7)
CREATE TABLE IF NOT EXISTS work_experiences (
    id            UUID         PRIMARY KEY,
    user_id       UUID         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_name  VARCHAR(150) NOT NULL,
    position      VARCHAR(150) NOT NULL DEFAULT '',
    start_date    DATE         NOT NULL,
    end_date      DATE,
    is_current    BOOLEAN      NOT NULL DEFAULT FALSE,
    description   TEXT         NOT NULL DEFAULT '',
    thumbnail_url TEXT         NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_work_experiences_user_id ON work_experiences(user_id);
