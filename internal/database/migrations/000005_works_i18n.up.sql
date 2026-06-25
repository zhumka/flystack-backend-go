-- Локализация текстовых полей works: TEXT → JSONB {ru,en} (§11 ТЗ).
-- Существующие значения дублируются в обе локали — администратор правит en позже.
-- Публичная выдача резолвит нужную локаль на лету (->>'ru' / ->>'en').

ALTER TABLE works ALTER COLUMN title     DROP DEFAULT;
ALTER TABLE works ALTER COLUMN subtitle  DROP DEFAULT;
ALTER TABLE works ALTER COLUMN tagline   DROP DEFAULT;
ALTER TABLE works ALTER COLUMN challenge DROP DEFAULT;
ALTER TABLE works ALTER COLUMN solution  DROP DEFAULT;
ALTER TABLE works ALTER COLUMN result    DROP DEFAULT;

ALTER TABLE works ALTER COLUMN title     TYPE JSONB USING jsonb_build_object('ru', title,     'en', title);
ALTER TABLE works ALTER COLUMN subtitle  TYPE JSONB USING jsonb_build_object('ru', subtitle,  'en', subtitle);
ALTER TABLE works ALTER COLUMN tagline   TYPE JSONB USING jsonb_build_object('ru', tagline,   'en', tagline);
ALTER TABLE works ALTER COLUMN challenge TYPE JSONB USING jsonb_build_object('ru', challenge, 'en', challenge);
ALTER TABLE works ALTER COLUMN solution  TYPE JSONB USING jsonb_build_object('ru', solution,  'en', solution);
ALTER TABLE works ALTER COLUMN result    TYPE JSONB USING jsonb_build_object('ru', result,    'en', result);

ALTER TABLE works ALTER COLUMN title     SET DEFAULT '{}'::jsonb;
ALTER TABLE works ALTER COLUMN subtitle  SET DEFAULT '{}'::jsonb;
ALTER TABLE works ALTER COLUMN tagline   SET DEFAULT '{}'::jsonb;
ALTER TABLE works ALTER COLUMN challenge SET DEFAULT '{}'::jsonb;
ALTER TABLE works ALTER COLUMN solution  SET DEFAULT '{}'::jsonb;
ALTER TABLE works ALTER COLUMN result    SET DEFAULT '{}'::jsonb;