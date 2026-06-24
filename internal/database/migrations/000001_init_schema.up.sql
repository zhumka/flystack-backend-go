-- Этап 1: начальная схема БД (см. §8 ТЗ).
-- Первичные ключи — UUID (gen_random_uuid доступен в PostgreSQL ≥ 13),
-- временные метки — timestamptz.

-- На случай старых версий PostgreSQL подстрахуемся расширением.
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- --- users ---------------------------------------------------------------
CREATE TABLE users (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email          TEXT UNIQUE,
    password_hash  TEXT,
    name           TEXT NOT NULL DEFAULT '',
    role           TEXT NOT NULL DEFAULT 'user'
                       CHECK (role IN ('user', 'admin')),
    email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    auth_provider  TEXT NOT NULL DEFAULT 'email'
                       CHECK (auth_provider IN ('email', 'google', 'telegram')),
    google_id      TEXT UNIQUE,
    telegram_id    TEXT UNIQUE,
    avatar_url     TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- --- email_verifications -------------------------------------------------
CREATE TABLE email_verifications (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token      TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used       BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX idx_email_verifications_user_id ON email_verifications (user_id);

-- --- works ---------------------------------------------------------------
CREATE TABLE works (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug       TEXT NOT NULL UNIQUE,
    title      TEXT NOT NULL,
    subtitle   TEXT NOT NULL DEFAULT '',
    category   TEXT NOT NULL,
    year       INTEGER,
    cover_url  TEXT,
    tagline    TEXT NOT NULL DEFAULT '',
    challenge  TEXT NOT NULL DEFAULT '',
    solution   TEXT NOT NULL DEFAULT '',
    result     TEXT NOT NULL DEFAULT '',
    metrics    JSONB NOT NULL DEFAULT '[]'::jsonb,
    services   TEXT[] NOT NULL DEFAULT '{}',
    gallery    TEXT[] NOT NULL DEFAULT '{}',
    published  BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_works_category ON works (category);
CREATE INDEX idx_works_published ON works (published);

-- --- reviews -------------------------------------------------------------
CREATE TABLE reviews (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    work_id      UUID NOT NULL REFERENCES works (id) ON DELETE CASCADE,
    author_name  TEXT NOT NULL DEFAULT '',
    role_text    TEXT NOT NULL DEFAULT '',
    rating       SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    text         TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'pending'
                     CHECK (status IN ('pending', 'approved', 'rejected')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    moderated_at TIMESTAMPTZ,
    moderated_by UUID REFERENCES users (id) ON DELETE SET NULL
);

CREATE INDEX idx_reviews_status ON reviews (status);
CREATE INDEX idx_reviews_work_id ON reviews (work_id);
CREATE INDEX idx_reviews_user_id ON reviews (user_id);

-- --- leads (заявки) ------------------------------------------------------
CREATE TABLE leads (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL DEFAULT '',
    contact    TEXT NOT NULL,
    service    TEXT NOT NULL DEFAULT '',
    budget     TEXT NOT NULL DEFAULT '',
    message    TEXT NOT NULL DEFAULT '',
    status     TEXT NOT NULL DEFAULT 'new'
                   CHECK (status IN ('new', 'in_progress', 'done')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_leads_status ON leads (status);

-- --- site_content (контент сайта, ru/en) ---------------------------------
CREATE TABLE site_content (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key        TEXT NOT NULL,
    locale     TEXT NOT NULL CHECK (locale IN ('ru', 'en')),
    value      JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID REFERENCES users (id) ON DELETE SET NULL,
    UNIQUE (key, locale)
);
