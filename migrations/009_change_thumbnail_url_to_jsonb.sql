-- Migration: Change thumbnail_url in work_experiences from TEXT to JSONB array
ALTER TABLE work_experiences
ALTER COLUMN thumbnail_url DROP DEFAULT;

ALTER TABLE work_experiences
ALTER COLUMN thumbnail_url TYPE JSONB
USING CASE
    WHEN thumbnail_url IS NULL OR btrim(thumbnail_url) = '' THEN '[]'::jsonb
    ELSE jsonb_build_array(thumbnail_url)
END;

ALTER TABLE work_experiences
ALTER COLUMN thumbnail_url SET DEFAULT '[]'::jsonb;

ALTER TABLE work_experiences
ALTER COLUMN thumbnail_url SET NOT NULL;
