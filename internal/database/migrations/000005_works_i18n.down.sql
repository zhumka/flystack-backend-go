-- Откат локализации works: JSONB {ru,en} → TEXT (берём ru, fallback en).

ALTER TABLE works ALTER COLUMN title     DROP DEFAULT;
ALTER TABLE works ALTER COLUMN subtitle  DROP DEFAULT;
ALTER TABLE works ALTER COLUMN tagline   DROP DEFAULT;
ALTER TABLE works ALTER COLUMN challenge DROP DEFAULT;
ALTER TABLE works ALTER COLUMN solution  DROP DEFAULT;
ALTER TABLE works ALTER COLUMN result    DROP DEFAULT;

ALTER TABLE works ALTER COLUMN title     TYPE TEXT USING COALESCE(title->>'ru',     title->>'en',     '');
ALTER TABLE works ALTER COLUMN subtitle  TYPE TEXT USING COALESCE(subtitle->>'ru',  subtitle->>'en',  '');
ALTER TABLE works ALTER COLUMN tagline   TYPE TEXT USING COALESCE(tagline->>'ru',   tagline->>'en',   '');
ALTER TABLE works ALTER COLUMN challenge TYPE TEXT USING COALESCE(challenge->>'ru', challenge->>'en', '');
ALTER TABLE works ALTER COLUMN solution  TYPE TEXT USING COALESCE(solution->>'ru',  solution->>'en',  '');
ALTER TABLE works ALTER COLUMN result    TYPE TEXT USING COALESCE(result->>'ru',    result->>'en',    '');

ALTER TABLE works ALTER COLUMN subtitle  SET DEFAULT '';
ALTER TABLE works ALTER COLUMN tagline   SET DEFAULT '';
ALTER TABLE works ALTER COLUMN challenge SET DEFAULT '';
ALTER TABLE works ALTER COLUMN solution  SET DEFAULT '';
ALTER TABLE works ALTER COLUMN result    SET DEFAULT '';