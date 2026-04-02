-- Ключ для идемпотентного upsert. Несколько строк с scrape_key IS NULL допустимы.
ALTER TABLE bank_deposit_products
ADD COLUMN IF NOT EXISTS scrape_key VARCHAR(64);

CREATE UNIQUE INDEX IF NOT EXISTS uq_bank_deposit_products_scrape_key
ON bank_deposit_products (scrape_key);
