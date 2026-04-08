# Deposit Monitoring  — проектный чертёж

Веб-приложение для отслеживания выгодных вкладов в банках РФ: каталог предложений банков, личный кабинет с пользовательскими вкладами, расчёт доходности с капитализацией, дашборд.

---

## 1. Архитектура (Clean / Hexagonal)

Цель: домен и use-case не зависят от HTTP, PostgreSQL, Redis и парсеров. Всё внешнее — за **портами** (интерфейсы); реализации — **адаптеры**.

```
┌─────────────────────────────────────────────────────────────────┐
│                        Delivery (вход)                          │
│  HTTP API (chi/gin/fiber) · future: gRPC, jobs (cron)           │
└───────────────────────────────┬─────────────────────────────────┘
                                │
┌───────────────────────────────▼─────────────────────────────────┐
│                    Application (use cases)                       │
│  RegisterUser, AddUserDeposit, ListDashboard, SyncBankRates…    │
└───────────────────────────────┬─────────────────────────────────┘
                                │
        ┌───────────────────────┼───────────────────────┐
        ▼                       ▼                       ▼
┌───────────────┐     ┌─────────────────┐     ┌───────────────────┐
│    Domain     │     │  Ports (out)     │     │  Ports (in)        │
│  entities,    │     │  DepositRepo,    │     │  (редко: события)  │
│  value obj,   │     │  ProductRepo,    │     └───────────────────┘
│  pure calc    │     │  BankRatesSource,│
└───────────────┘     │  Cache, Clock    │
                      └────────┬────────┘
                               │
┌──────────────────────────────▼──────────────────────────────────┐
│                         Adapters (выход)                        │
│  postgres · redis · http clients к открытым API банков ·        │
│  scrapers (ограниченно, robots.txt, юр. ограничения) · файлы    │
└───────────────────────────────────────────────────────────────────┘
```

### Структура каталогов 

```
rf-deposit-monitor/
├── cmd/
│   └── api/                 # точка входа HTTP API
├── internal/
│   ├── domain/              # сущности, ошибки домена, чистая математика доходности
│   ├── application/         # сервисы приложения, оркестрация use-case
│   ├── ports/               # интерфейсы репозиториев, BankRatesProvider, Cache
│   └── adapters/
│       ├── http/            # handlers, middleware, DTO ↔ domain
│       ├── persistence/     # postgres (sqlc или repository на database/sql)
│       ├── cache/           # redis
│       ├── clock/           # контроль времени в тестах
│       └── banksource/      # коннекторы: API ЦБ/агрегаторов, парсеры (по одному пакету на источник)
├── pkg/                     # опционально: общие утилиты без импорта internal
├── migrations/              # goose/golang-migrate SQL
├── web/                     # React или встроенные статики для HTMX
├── docs/
└── docker-compose.yml       # postgres + redis + api
```

### Потоки данных 

1. **Каталог банковских вкладов**: периодический job или on-demand вызывает `BankRatesProvider` → нормализует в `BankDepositProduct` → upsert в PostgreSQL → кэш в Redis для публичного списка.
2. **ЛК пользователя**: JWT/session → `UserDeposit` CRUD → расчёты доходности читают ставку/капитализацию из snapshot на вкладе (чтобы история не «прыгала» при смене ставки в каталоге).
3. **Дашборд**: агрегирует пользовательские вклады + применяет `ProfitabilityCalculator` для горизонтов 1/3/6/12 мес.

---

## 2. Сервисы

| Сервис / модуль | Ответственность |
|-----------------|-----------------|
| **Auth** | Регистрация, вход, refresh, хэш паролей, привязка `user_id` к сессии/JWT |
| **Users** | Профиль, настройки (валюта отображения, часовой пояс опционально) |
| **Catalog Sync** | Получение/нормализация данных о продуктах вкладов из внешних источников, дедупликация по банку+названию+срок |
| **Bank Products (read)** | Публичный/авторизованный поиск и фильтры по каталогу (ставка, срок, капитализация, валюта) |
| **User Deposits** | CRUD вкладов пользователя: из каталога (ссылка на product_id) или полностью ручной ввод |
| **Profitability** | Расчёт начислений с учётом капитализации (ежемесячная/ежеквартальная/в конце срока), прогноз на фиксированные горизонты |
| **Dashboard** | Сводка: сумма тел, начисленный/прогнозный доход, разбивка по вкладам |
| **Cache** | Redis: горячий каталог, rate-limit на API, опционально сессии |

*Отдельный микросервис на старте не обязателен*: модули живут в одном binary (`cmd/api`), фоновые задачи — goroutine + `robfig/cron` или отдельный `cmd/worker` при росте нагрузки.

---

## 3. База данных (PostgreSQL)

### Принципы

- Вклады пользователя хранят **снимок условий** (ставка, тип капитализации, даты), чтобы отчёты были воспроизводимыми.
- Каталог продуктов обновляется синхронизатором; версии можно вести через `updated_at` + опционально `source_payload` (JSONB) для аудита.

### Таблицы (логическая схема)

**users**

| Колонка | Тип | Описание |
|---------|-----|----------|
| id | UUID PK | |
| email | VARCHAR UNIQUE | |
| password_hash | VARCHAR | |
| created_at, updated_at | TIMESTAMPTZ | |

**bank_deposit_products** (каталог из банков/агрегаторов)

| Колонка | Тип | Описание |
|---------|-----|----------|
| id | UUID PK | |
| bank_name | VARCHAR | |
| bank_id_external | VARCHAR NULL | код/ид с источника |
| product_name | VARCHAR | |
| currency | CHAR(3) | RUB и т.д. |
| interest_rate_annual | NUMERIC(7,4) | годовая, % |
| term_days_min, term_days_max | INT NULL | срок в днях |
| capitalization | VARCHAR | `none`, `monthly`, `quarterly`, `annual`, `at_maturity` |
| min_amount | NUMERIC(20,2) NULL | |
| is_active | BOOLEAN | снят с публикации |
| source | VARCHAR | `cbr`, `manual`, `scraper_*` |
| source_url | TEXT NULL | |
| metadata | JSONB NULL | сырые условия |
| created_at, updated_at | TIMESTAMPTZ | |

Индексы: `(is_active, interest_rate_annual DESC)`, GIN по `metadata` при необходимости.

**user_deposits**

| Колонка | Тип | Описание |
|---------|-----|----------|
| id | UUID PK | |
| user_id | UUID FK → users | |
| product_id | UUID NULL FK → bank_deposit_products | NULL = только ручной |
| title | VARCHAR | название для пользователя |
| principal | NUMERIC(20,2) | тело |
| currency | CHAR(3) | |
| rate_annual_snapshot | NUMERIC(7,4) | ставка на момент добавления/редактирования |
| capitalization_snapshot | VARCHAR | как в каталоге |
| opened_at | DATE | |
| maturity_at | DATE NULL | если известен срок |
| is_manual | BOOLEAN | true если полностью ручной |
| notes | TEXT NULL | |
| created_at, updated_at | TIMESTAMPTZ | |

Индекс: `(user_id, opened_at)`.

**Опционально** `refresh_tokens` / `sessions` для cookie-based auth.

---

## 4. API (REST, версия v1)

Префикс: `/api/v1`. Ответы JSON. Ошибки: `{ "error": { "code", "message" } }`.

### Auth / пользователь

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/auth/register` | email, password → user |
| POST | `/auth/login` | email, password → access (+ refresh при JWT pair) |
| POST | `/auth/refresh` | refresh → новый access |
| GET | `/me` | текущий пользователь |

### Каталог (можно кэшировать в Redis)

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/catalog/deposits` | query: `min_rate`, `term_days`, `capitalization`, `bank`, `page`, `limit` |
| GET | `/catalog/deposits/:id` | карточка продукта |

### Админ / операции (защита role=admin или internal token)

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/admin/catalog/sync` | триггер синхронизации источников |

### Личный кабинет — вклады

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/deposits` | список вкладов пользователя |
| POST | `/deposits` | создать: тело с `product_id` **или** полный ручной набор полей |
| GET | `/deposits/:id` | детали |
| PATCH | `/deposits/:id` | частичное обновление (ставка-snapshot, сумма, даты) |
| DELETE | `/deposits/:id` | удалить |

### Доходность и дашборд

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/deposits/:id/projection` | query: горизонты `1m,3m,6m,12m` (или фиксированный набор) → начисленные суммы с капитализацией |
| GET | `/dashboard` | общий баланс (сумма тел), агрегированный доход/прогноз, список вкладов с краткими метриками |

### Здоровье

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/health` | liveness |
| GET | `/ready` | postgres + redis ping |

---

## 5. Расчёт доходности (домен)

- **Без капитализации**: простая формула `P * (r/100) * (days/365)` на горизонт (или фактический/банковский день count — зафиксировать в домене).
- **С капитализацией**: дискретные периоды (месяц ≈ 1/12 года или календарные месяцы — **явно выбрать и документировать** в коде); на каждом шаге капитализация начисляется на текущий остаток.
- Горизонты **1 / 3 / 6 / 12 месяцев**: если `maturity_at` раньше горизонта — отдавать факт до даты окончания + пометка в ответе.

---

## 6. Источники данных (РФ)

Юридически и технически предпочтительны **официальные API и открытые данные** (сайт банка, агрегаторы с API). Парсинг HTML — запасной вариант с уважением к `robots.txt`, частотой запросов и ToS. Первый этап: **ручной CSV/админ-импорт + 1–2 стабильных источника**, затем расширение `banksource`.

---

## 7. Frontend

- **React**: `web/` (Vite), отдельный деплой или embed static в Go `embed.FS`.
- **HTMX**: шаблоны + `web/` минимальный JS, быстрее для MVP дашборда.

Рекомендация: **React** при сложной фильтрации каталога и графиках; **HTMX** для быстрого MVP с серверным рендером фрагментов.

---

Файл `migrations/00001_init.sql` в этом репозитории содержит исполняемый DDL для PostgreSQL.
