# 1) Назначение, краткое описание и цель

**Проект:** минималистичный HTTP-сервис на Go с несколькими REST-эндпоинтами, валидацией входных данных, сериализацией ответов в JSON и persistance на SQLite.

**Цель:** получить производительный и простой в деплое сервис:

* быстрый старт (один бинарник + файл БД),
* предсказуемая схема данных (миграции, типобезопасные запросы),
* строгая валидация, корректные коды ошибок и стабильный контракт API,
* базовая наблюдаемость (логирование, health-checks, метрики),
* структура репозитория «по канону» Go (cmd/internal, модульность, тестируемость).

**Нефункциональные требования:**

* Go ≥ 1.22 (желательно 1.23+) — актуальный рантайм и стандартная библиотека.
* Без CGO по умолчанию (легкая сборка/доставка), единый бинарник.
* Idempotent-миграции, repeatable локальная и CI-среда.
* Zero-downtime подход к изменениям схемы: миграции только вперёд, обратимые.

---

# 2) Стек технологий и как их разложить в проекте

## Ядро

* **Язык/версия:** Go 1.22+ (1.23+ предпочтительно).
* **Сетевой стек:** `net/http` + **chi** (`github.com/go-chi/chi/v5`)
  Почему: минимализм, middlewares «из коробки» (logger, recover, compress, timeout), гибкая маршрутизация. Стандартного `ServeMux` тоже хватит, но chi ускорит рутину.
* **Сериализация:** стандартный `encoding/json`.
  (Опционально в будущем можно перейти на `goccy/go-json`, если станет узким местом.)
* **Валидация:** `github.com/go-playground/validator/v10`
  Де-факто стандарт, хорошо дружит со структурами DTO.

## Хранилище

* **SQLite драйвер:** `modernc.org/sqlite` (pure-Go)
  Почему: не нужен CGO, проще сборка/доставка. (Если потребуется нативная производительность — можно заменить на `github.com/mattn/go-sqlite3` с CGO.)
* **Доступ к БД:** `database/sql` + **sqlc** (`github.com/sqlc-dev/sqlc`)
  Почему: типобезопасные обертки из чистого SQL, без магии ORM, читаемые планы запросов, предсказуемая производительность.
* **Миграции:** **golang-migrate** (`github.com/golang-migrate/migrate/v4`)
  Почему: распространено, надёжно, CLI + библиотека, поддержка SQLite.
  Миграции держим в `db/migrations`, в бинарник встраиваем через `embed`.

## Конфигурация/запуск

* **Конфиг из env:** `github.com/caarlos0/env/v11` (+ `github.com/joho/godotenv` для локалки).
  Почему: 12-factor, минимум зависимостей, ясные структуры.
* **Логирование:** стандартный **`log/slog`** (Go ≥ 1.21)
  Цветной human-friendly вывод в dev можно через `github.com/lmittmann/tint`.
* **Метрики и профилирование (опционально с day-1):**

  * Prometheus: `github.com/prometheus/client_golang/prometheus/promhttp`
  * pprof: стандартная `net/http/pprof` (за отдельным роутом/guard).
* **Тестирование:** стандартный `testing` + `github.com/stretchr/testify` (assert/require).
* **Линт/статический анализ:** `golangci-lint` (включаем `staticcheck`, style/errchecks).
* **Скрипты:** `Makefile` или `Taskfile.yml` (на твой вкус, можно оба).
* **Документация API (после стабилизации):** OpenAPI через **oapi-codegen** или **ogen**.
  На старте можно обойтись `README` + примеры curl/HTTPie, затем добавить спецификацию и контрактные тесты.

## Принципы эксплуатации SQLite

* Включить `PRAGMA foreign_keys=ON`, `journal_mode=WAL`, разумный `busy_timeout`.
* Настроить пул соединений: `SetMaxOpenConns(1..4)` для SQLite, `SetMaxIdleConns(1)`, `SetConnMaxLifetime`.
* Файл БД в локальном каталоге данных (переменная окружения), для контейнера — volume.

---

# 3) Этапы разработки

**Этап 0. Инициализация**

* Выбрать версию Go (в `go.mod`), завести `README.md`.
* Настроить `golangci-lint`, `pre-commit` хуки (формат, линт, tests).
* Добавить базовую CI (GitHub Actions): `go mod download`, линт, тесты, билд.

**Этап 1. Домейн и контракты**

* Описать 2–4 простых ресурса (например: `users`, `notes` или `todos`): поля, ограничения, индексы.
* Выписать эндпоинты (черновой API контракт):
  `GET /healthz`, `GET /v1/items`, `POST /v1/items`, `GET /v1/items/{id}`, `PATCH /v1/items/{id}`, `DELETE /v1/items/{id}`.
  Зафиксировать коды ошибок и формат ответа об ошибке (единый JSON-envelope).

**Этап 2. Схема БД и миграции**

* Создать `db/migrations` с `0001_init.sql` (таблицы, индексы, внешние ключи).
* Подключить `golang-migrate` (CLI/скрипты), добавить make-таргеты: `migrate-up`, `migrate-down`.

**Этап 3. Доступ к данным**

* Подключить `sqlc`: описать SQL-запросы в `db/queries/*.sql`, сгенерировать код в `internal/repo/sqlc`.
* Завести интерфейсы репозиториев в `internal/repo` и реализацию на базе sqlc.

**Этап 4. Сервисный слой**

* В `internal/services` реализовать бизнес-правила: валидация инвариантов, трансформации DTO↔entity, обработка ошибок домена.

**Этап 5. HTTP-слой**

* Роутинг на `chi`, миддлы: request ID, recover, timeout, compress, logging.
* DTO-структуры запросов/ответов, валидация через `validator`.
* Единая модель ошибок (map доменных/инфраструктурных ошибок в HTTP-коды).
* `GET /healthz` (liveness), опционально `/readyz` (проверка БД/миграций).

**Этап 6. Наблюдаемость и эксплуатация**

* Логирование через `slog` (JSON в prod, человекочитаемо в dev).
* `/metrics` (Prometheus) — опционально.
* pprof под закрытым роутом/флагом — опционально.

**Этап 7. Тестирование**

* Unit-тесты сервисов и хендлеров (через `httptest`).
* Интеграционные тесты против временной SQLite БД (tmp-файл, миграции up/down).
* Контрактные тесты API (после появления OpenAPI — валидация схемой).

**Этап 8. Документация и DX**

* Обновить `README` (установка, запуск, миграции, примеры запросов).
* Добавить `Makefile`/`Taskfile` команды: `make dev`, `make test`, `make run`, `make migrate-up`, `make generate`.
* При необходимости: `Dockerfile` и `docker-compose.yaml` (с volume для БД).

**Этап 9. Хардненинг**

* Чёткие лимиты: таймауты HTTP-сервера, размер тела запроса, sane defaults.
* Graceful shutdown (context, закрытие пула БД).
* Политика версионирования API (`/v1`) и миграций.

---

# 4) Финальная структура репозитория (примерно, можно изменять)

```
.
├── cmd/
│   └── app/
│       └── main.go                    # точка входа: парсит конфиг, wiring, запуск сервера
│
├── internal/
│   ├── config/
│   │   └── config.go                  # определения конфигурации + парсинг из env
│   ├── db/
│   │   ├── migrations/               # *.sql, пронумерованные миграции (up/down)
│   │   └── embed.go                  # встраивание миграций в бинарник через //go:embed
│   ├── repo/
│   │   ├── sqlc/                     # сгенерированный код sqlc (не редактировать вручную)
│   │   ├── queries/                  # исходные *.sql для sqlc (SELECT/INSERT/UPDATE/DELETE)
│   │   └── repository.go             # интерфейсы репозиториев и адаптеры к sqlc
│   ├── services/
│   │   └── items.go                  # бизнес-логика (пример: ItemsService)
│   ├── httpserver/
│   │   ├── router.go                 # chi-роутер, монтирование эндпоинтов и middlewares
│   │   ├── handlers/
│   │   │   ├── items.go              # хендлеры: CRUD
│   │   │   └── health.go             # healthz/readyz
│   │   ├── dto/
│   │   │   └── items.go              # DTO запросов/ответов, json-теги, validate-теги
│   │   └── middleware/
│   │       ├── requestid.go
│   │       ├── logging.go
│   │       └── errors.go             # унификация ошибок → HTTP-ответов
│   ├── observability/
│   │   ├── logging.go                # инициализация slog, формат dev/prod
│   │   └── metrics.go                # promhttp, регистры (если включаем)
│   └── app/
│       └── app.go                    # сборка зависимостей (DI wiring), lifecycle, shutdown
│
├── pkg/
│   ├── errs/
│   │   └── errors.go                 # доменные/технические ошибки и маппинг
│   └── validate/
│       └── validate.go               # инициализация go-playground/validator и кастомные правила
│
├── api/
│   ├── openapi.yaml                  # (опционально) спецификация API
│   └── examples.http                 # примеры запросов (HTTPie/VSCode REST)
│
├── deployments/
│   ├── Dockerfile                    # (опционально) сборка бинарника
│   └── docker-compose.yaml           # (опционально) локальный запуск + volume для БД
│
├── scripts/
│   ├── migrate.sh                    # удобные обёртки над golang-migrate
│   └── seed.sh                       # сидирование локальных данных (опционально)
│
│
├── .golangci.yml                     # настройки линтера
├── Makefile                          # build/test/lint/run/migrate/generate
├── sqlc.yaml                         # конфиг генератора sqlc
├── .env.example                      # пример локальных переменных окружения
├── go.mod
├── go.sum
└── README.md                         # установка, запуск, примеры, troubleshooting
```

---

## Нюансы и договорённости (важно)

* **Версионирование API:** сразу `/v1/…`, чтобы безломно эволюционировать.
* **Единый формат ошибок:** `{ "error": { "code": "…", "message": "…" } }` + трасс-ID в ответе (из request-id).
* **Таймауты и лимиты:** server read/write timeouts, max request body, context-timeouts в сервисах/репозиториях.
* **SQLite режимы:** `WAL`, `foreign_keys=ON`, `busy_timeout`, аккуратный пул.
* **Embed миграций:** бинарник сам умеет прогонять миграции при старте (флаг/переменная для включения).
* **DX:** `make dev` запускает локально: загрузка env, миграции, сервер, логирование в dev-формате.
* **Эвристика простоты:** пока нагрузка не упирается в JSON/SQLite — оставляем stdlib; оптимизации только по метрикам.
