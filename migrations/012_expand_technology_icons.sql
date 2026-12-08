ALTER TABLE technologies
DROP CONSTRAINT IF EXISTS technologies_icon_check;

ALTER TABLE technologies
ADD CONSTRAINT technologies_icon_check
CHECK (icon IS NULL OR icon IN (
    'code', 'cloud', 'cpu', 'globe', 'zap',
    'pliers', 'gear', 'wrench', 'database', 'terminal'
));
