-- Migration: Add unique slug column to work_experiences table (PostgreSQL, UTC+7)
ALTER TABLE work_experiences
ADD COLUMN IF NOT EXISTS slug VARCHAR(200);

-- Backfill existing rows with a unique slug based on position + short id
UPDATE work_experiences
SET slug = TRIM(BOTH '-' FROM regexp_replace(lower(position || '-' || company_name), '[^a-z0-9]+', '-', 'g')) || '-' || left(id::text, 8)
WHERE slug IS NULL OR slug = '';

ALTER TABLE work_experiences
ALTER COLUMN slug SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_work_experiences_slug ON work_experiences(slug);
