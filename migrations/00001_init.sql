-- RF Deposit Monitor — initial schema
-- PostgreSQL 14+

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(320) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE bank_deposit_products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bank_name VARCHAR(255) NOT NULL,
    bank_id_external VARCHAR(128),
    product_name VARCHAR(512) NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'RUB',
    interest_rate_annual NUMERIC(7, 4) NOT NULL,
    term_days_min INT,
    term_days_max INT,
    capitalization VARCHAR(32) NOT NULL DEFAULT 'none',
    min_amount NUMERIC(20, 2),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    source VARCHAR(64) NOT NULL DEFAULT 'manual',
    source_url TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_capitalization CHECK (
        capitalization IN (
            'none',
            'monthly',
            'quarterly',
            'annual',
            'at_maturity'
        )
    ),
    CONSTRAINT chk_term_range CHECK (
        term_days_min IS NULL
        OR term_days_max IS NULL
        OR term_days_min <= term_days_max
    )
);

CREATE INDEX idx_products_active_rate ON bank_deposit_products (is_active, interest_rate_annual DESC);
CREATE INDEX idx_products_bank ON bank_deposit_products (bank_name);

CREATE TABLE user_deposits (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    product_id UUID REFERENCES bank_deposit_products (id) ON DELETE SET NULL,
    title VARCHAR(512) NOT NULL,
    principal NUMERIC(20, 2) NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'RUB',
    rate_annual_snapshot NUMERIC(7, 4) NOT NULL,
    capitalization_snapshot VARCHAR(32) NOT NULL DEFAULT 'none',
    opened_at DATE NOT NULL,
    maturity_at DATE,
    is_manual BOOLEAN NOT NULL DEFAULT FALSE,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_user_capitalization CHECK (
        capitalization_snapshot IN (
            'none',
            'monthly',
            'quarterly',
            'annual',
            'at_maturity'
        )
    ),
    CONSTRAINT chk_principal_positive CHECK (principal > 0)
);

CREATE INDEX idx_user_deposits_user ON user_deposits (user_id, opened_at DESC);
