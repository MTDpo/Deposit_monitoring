-- Ограничение валют для ЛК и каталога (RUB / KZT / USD).
ALTER TABLE user_deposits
DROP CONSTRAINT IF EXISTS chk_user_deposit_currency;

ALTER TABLE user_deposits
ADD CONSTRAINT chk_user_deposit_currency CHECK (currency IN ('RUB', 'KZT', 'USD'));

ALTER TABLE bank_deposit_products
DROP CONSTRAINT IF EXISTS chk_bank_product_currency;

ALTER TABLE bank_deposit_products
ADD CONSTRAINT chk_bank_product_currency CHECK (currency IN ('RUB', 'KZT', 'USD'));
