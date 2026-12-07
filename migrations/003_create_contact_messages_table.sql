-- Migration: Create contact_messages table (PostgreSQL, UTC+7)
CREATE TABLE IF NOT EXISTS contact_messages (
    id             UUID         PRIMARY KEY,
    sender_name    VARCHAR(150) NOT NULL,
    sender_email   VARCHAR(150) NOT NULL,
    company_name   VARCHAR(150) NOT NULL DEFAULT '',
    subject        VARCHAR(200) NOT NULL DEFAULT '',
    message        TEXT         NOT NULL,
    attachment_url TEXT         NOT NULL DEFAULT '',
    is_read        BOOLEAN      NOT NULL DEFAULT FALSE,
    read_at        TIMESTAMPTZ,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_contact_messages_is_read ON contact_messages(is_read);
