-- Суммарный баланс (тело вкладов) пользователя в RUB.
SELECT COALESCE(SUM(ud.principal), 0)::double precision AS total_balance
FROM user_deposits ud
WHERE ud.user_id = $1::uuid
  AND ud.currency = 'RUB';
