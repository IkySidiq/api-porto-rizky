-- Migration: Create marquee_items table (PostgreSQL, UTC+7)
CREATE TABLE IF NOT EXISTS marquee_items (
    id         UUID        PRIMARY KEY,
    items      JSONB       NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed initial tech stack / marquee items
INSERT INTO marquee_items (id, items)
VALUES (
    '01937480-0000-7000-8000-000000000010',
    '["NEXT.JS 16", "TYPESCRIPT", "GOLANG", "POSTGRESQL", "REST API", "TAILWIND CSS", "HTTPONLY AUTH", "ASIA/JAKARTA UTC+7"]'::jsonb
)
ON CONFLICT (id) DO NOTHING;
