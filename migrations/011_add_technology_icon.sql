ALTER TABLE technologies
ADD COLUMN IF NOT EXISTS icon VARCHAR(20);

ALTER TABLE technologies
ADD CONSTRAINT technologies_icon_check
CHECK (icon IS NULL OR icon IN ('code', 'cloud', 'cpu', 'globe', 'zap'));
