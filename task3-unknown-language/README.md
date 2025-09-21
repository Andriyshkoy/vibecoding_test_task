# API Keys Vault

API Keys Vault — само-хостящийся сервис для хранения и ротации сервисных токенов. Приложение написано на Go и следует принципам Clean Architecture: слой домена изолирован, зависимости направлены внутрь, тесты могут работать без инфраструктуры.

## Возможности

- CRUD для провайдеров и секретов
- Шифрование значений (AES-GCM) с ключом из окружения
- Маскирование значений при выдаче и строгая валидация
- Аудит всех операций, отдельный лог по раскрытиям
- Управление machine-токенами и bootstrap-токен через `INITIAL_ADMIN_TOKEN`
- Наблюдаемость: структурные логи, `/metrics`, health/ready endpoints

## Стек

- Go 1.23, Chi, `database/sql`
- SQLite (`modernc.org/sqlite`) + миграции `golang-migrate`
- Валидация `go-playground/validator`
- Метрики `prometheus/client_golang`

## Структура проекта

```
cmd/app            # точка входа
internal/app       # сборка зависимостей и запуск
internal/config    # конфигурация из env
internal/db        # соединение + миграции (embed)
internal/repo      # sqlc + адаптеры
internal/services  # бизнес-логика
internal/httpserver# роутер, middleware, handlers, dto
internal/testutil  # вспомогательные утилиты для тестов
pkg/errs, pkg/validate
api/examples.http  # примеры запросов
```

## Быстрый старт

```bash
go run ./cmd/app           # запуск сервера
go test ./...              # запустить тесты
make build|test|lint|run   # удобные шорткаты
make generate              # пересобрать код sqlc
```

Не забудьте подготовить ENV (см. `.env.example`). Ключ шифрования должен быть 16/24/32 байта (можно base64).

### Переменные окружения

| Переменная | Назначение | По умолчанию |
|------------|------------|--------------|
| `APP_ENV` | окружение (development/production) | `development` |
| `ENCRYPTION_KEY` | ключ для AES-GCM | — (обязательно) |
| `INITIAL_ADMIN_TOKEN` | bootstrap-токен (пишется в БД при старте) | пусто |
| `SERVER_PORT` | порт HTTP-сервера | `8080` |
| `SERVER_MAX_BODY_BYTES` | лимит тела запроса | `1048576` |
| `DB_PATH` | путь к файлу БД | `./data/vault.db` |
| `DB_RUN_MIGRATIONS` | выполнять миграции при старте | `true` |
| `METRICS_ENABLED` | включить `/metrics` | `true` |
| `SECURITY_REQUEST_ID_HEADER` | заголовок для request-id | `X-Request-ID` |

### Health/Ready/Metrics

- `GET /healthz` — liveness
- `GET /readyz` — проверка подключения к БД
- `GET /metrics` — Prometheus-метрики (если включены)

### Bootstrap админ-токена

Если задать `INITIAL_ADMIN_TOKEN`, приложение разместит токен `bootstrap-admin` со скоупом `read:credentials`. Токен создаётся один раз; при повторном запуске, если уже есть, повторной записи не будет.

## API кратко

Все запросы версии `v1`. Для авторизации в тестовом режиме используются заголовки:

- `X-Actor` — идентификатор оператора (по умолчанию `anonymous`)
- `X-Roles` — роли (`admin`, `member`, `automation`)
- `X-Scopes` — списки скоупов через запятую

### Providers

- `POST /v1/providers`
- `GET /v1/providers`
- `GET /v1/providers/{id}`

### Credentials

- `POST /v1/credentials`
- `GET /v1/credentials`
- `GET /v1/credentials/{id}`
- `PUT /v1/credentials/{id}` — обновление мета-данных
- `POST /v1/credentials/{id}:rotate`
- `POST /v1/credentials/{id}:revoke`
- `POST /v1/credentials/{id}:reveal`

### App Tokens & Audit

- `POST /v1/app-tokens`
- `GET /v1/app-tokens`
- `POST /v1/app-tokens/{id}:revoke`
- `GET /v1/audit`

Примеры запросов находятся в `api/examples.http`.

## Тесты и качество

- Unit/интеграционные тесты покрывают репозитории, сервисы и HTTP-слой.
- `go test ./...` — все тесты проходят без внешних зависимостей (SQLite в temp-файлах).
- `golangci-lint` настроен через `.golangci.yml` (gofmt, govet, revive, staticcheck, gosec).

## Наблюдаемость

- Логи на `slog`, в dev режиме цветной вывод через `tint`.
- Метрики: `requests_total`, `reveal_total`, `reveal_denied_total`, `credentials_expiring_total`, `db_latency_seconds`.
- Request ID пробрасывается в заголовках и ответах.

## Дополнительно

- Миграции хранятся в `internal/db/migrations` и встраиваются через `embed`.
- `sqlc.yaml` описывает генерацию типобезопасных запросов.
- `api/examples.http` можно использовать с VS Code REST Client или `httpie`.

