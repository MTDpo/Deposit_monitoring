-- Вклады пользователя для аналитики: тело + ставка + банк из каталога.
-- Ручные вклады (product_id IS NULL): bank_name заменяется на метку.
SELECT
    ud.principal::double precision AS principal,
    ud.currency::text AS currency,
    ud.rate_annual_snapshot::double precision AS rate_annual_snapshot,
    ud.capitalization_snapshot::text AS capitalization_snapshot,
    COALESCE(
        bdp.bank_name,
        CASE
            WHEN ud.is_manual THEN 'Ручной ввод'
            ELSE 'Не указан'
        END
    ) AS bank_name
FROM user_deposits ud
LEFT JOIN bank_deposit_products bdp ON bdp.id = ud.product_id
WHERE ud.user_id = $1::uuid
  AND ud.currency IN ('RUB', 'KZT', 'USD')
ORDER BY ud.currency, ud.opened_at DESC;
