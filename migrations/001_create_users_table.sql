-- Migration: Create users table (PostgreSQL, UTC+7)
CREATE TABLE IF NOT EXISTS users (
    id            UUID         PRIMARY KEY,
    name          VARCHAR(150) NOT NULL,
    username      VARCHAR(50)  NOT NULL UNIQUE,
    phone         VARCHAR(30)  NOT NULL DEFAULT '',
    email         VARCHAR(150) NOT NULL UNIQUE,
    linkedin      VARCHAR(255) NOT NULL DEFAULT '',
    telegram      VARCHAR(100) NOT NULL DEFAULT '',
    role          VARCHAR(30)  NOT NULL DEFAULT 'user',
    password_hash TEXT         NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Seed 1 initial owner account
-- Default password below is bcrypt hash for: "OwnerPassword123!" (GANTI segera setelah login pertama!)
INSERT INTO users (id, name, username, phone, email, linkedin, telegram, role, password_hash)
VALUES (
    '01937480-0000-7000-8000-000000000001',
    'Rizky Purnama Sidiq',
    'ikysidiq',
    '+6285864809019',
    'rpurnamasidiq@gmail.com',
    'https://linkedin.com/in/rizkysidiq',
    '@rizkysidiq',
    'owner',
    '$2a$10$1AXaiUCDq03Ps7v.wq2BRu9albN9GkMGoFQjTdkTJXss/qhFrwGiW'
)
ON CONFLICT (email) DO NOTHING;
