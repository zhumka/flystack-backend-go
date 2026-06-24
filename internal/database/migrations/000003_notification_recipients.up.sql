-- Этап 3: получатели уведомлений (заявки, позже — модерация отзывов).
-- Управляются администратором (CRUD в админке). Получатель должен иметь
-- хотя бы один канал: Telegram chat_id и/или email (для fallback при сбое TG).
CREATE TABLE notification_recipients (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    label            TEXT NOT NULL DEFAULT '',
    telegram_chat_id TEXT,
    email            TEXT,
    active           BOOLEAN NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (telegram_chat_id IS NOT NULL OR email IS NOT NULL)
);

CREATE INDEX idx_notification_recipients_active ON notification_recipients (active);
