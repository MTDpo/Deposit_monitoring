-- Условия досрочного снятия / гибкости (для ранжирования рекомендаций).
ALTER TABLE bank_deposit_products
ADD COLUMN IF NOT EXISTS withdrawal_strictness VARCHAR(16) NOT NULL DEFAULT 'unknown';

ALTER TABLE bank_deposit_products DROP CONSTRAINT IF EXISTS chk_withdrawal_strictness;

ALTER TABLE bank_deposit_products
ADD CONSTRAINT chk_withdrawal_strictness CHECK (
    withdrawal_strictness IN ('unknown', 'flexible', 'moderate', 'strict')
);
