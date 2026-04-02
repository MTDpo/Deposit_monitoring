-- Уведомления о более выгодной ставке в каталоге (после синка).
CREATE TABLE user_rate_alert_prefs (
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    currency CHAR(3) NOT NULL,
    notify_if_rate_above_pct NUMERIC(7, 4) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, currency),
    CONSTRAINT chk_alert_currency CHECK (currency IN ('RUB', 'KZT', 'USD'))
);

CREATE TABLE user_notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind VARCHAR(32) NOT NULL DEFAULT 'better_rate',
    title TEXT NOT NULL,
    body TEXT,
    product_id UUID REFERENCES bank_deposit_products (id) ON DELETE SET NULL,
    best_rate NUMERIC(7, 4),
    currency CHAR(3) NOT NULL,
    read_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_notif_currency CHECK (currency IN ('RUB', 'KZT', 'USD'))
);

CREATE INDEX idx_user_notifications_unread ON user_notifications (user_id, created_at DESC)
WHERE read_at IS NULL;

CREATE INDEX idx_user_notifications_user ON user_notifications (user_id, created_at DESC);
