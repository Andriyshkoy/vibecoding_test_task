## «API Keys Vault» — сейф для сервисных ключей

**Что решаем:** в командах часто теряются токены интеграций (Slack, GitHub, Telegram bots и т. п.). Нужен легкий self-hosted сервис, где можно хранить, версионировать и помечать ключи окружениями.

**Ключевые фичи:** CRUD для провайдеров/ключей, валидация формата (regex, длина, allowed chars), маскирование при выдаче, теги окружений, аудит-лог изменений, «советы» по срокам ротации.

**Почему удобно:** простой JSON API, строгая валидация, SQLite как один файл — готово к оффлайн/локальному деплою.

---

## 1) Бизнес-цель и задачи

* **Цель:** централизованно хранить сервисные токены и пароли приложений, исключив хаос из Notion/README/чатов.
* **Бизнес-задачи:**

  * Быстрый поиск и выдача действующих ключей по сервису/окружению.
  * Снижение инцидентов из-за утечек (маскирование при чтении, ролевая выдача).
  * Прозрачность ротаций: история изменений, срок годности, метки «expiring soon».
  * Предсказуемый контракт API для автоматизаций (CI/CD, скрипты).

## 2) Пользовательские роли

* **Admin**: создаёт провайдеров, задаёт политики, видит полный секрет.
* **Member (read-only)**: читает маскированные значения, может запросить раскрытие (по флагу разрешения).
* **Automation (machine)**: читает секреты по сервисному токену приложения (scoped access).

## 3) Основные сущности

* **Provider**: `id`, `name` (e.g., “GitHub”, “Slack”), `description`, `created_at`.
* **Credential**: `id`, `provider_id`, `env` (`dev|staging|prod|custom`), `key_name` (e.g., `GITHUB_TOKEN`), `value` (encrypted at rest), `mask_hint` (первые/последние N символов), `expires_at` (nullable), `tags` (array), `created_at`, `updated_at`, `rotated_at`, `is_revoked`.
* **AuditLog**: `id`, `actor` (user/service), `action` (`create|update|revoke|reveal`), `target_type` (`provider|credential`), `target_id`, `metadata` (JSON), `created_at`.
* **AppToken** (для machine-доступа): `id`, `name`, `scopes` (e.g., `read:credentials`), `hash`, `created_at`, `revoked_at`.

## 4) Ключевые юзер-стори

1. **Как админ** я создаю провайдера и добавляю credential для PROD, указываю срок действия на 90 дней.
2. **Как разработчик** я быстро нахожу `SLACK_BOT_TOKEN` для STAGING, вижу маску и дату экспирации.
3. **Как automation** я по app-токену запрашиваю credential для деплоя и получаю полный секрет (если разрешено).
4. **Как админ** я ревокну секрет при увольнении сотрудника и вижу это в аудите.
5. **Как админ** я смотрю список soon-to-expire секретов (например, 14 дней до истечения).

## 5) API (черновой контракт)

Версионирование: `/v1`.

* **Providers**

  * `POST /v1/providers` — создать провайдера (валидация: уникальность имени).
  * `GET /v1/providers` — список (поиск по name/тегам).
  * `GET /v1/providers/{id}` — карточка.
  * `DELETE /v1/providers/{id}` — мягкое удаление (если введём).

* **Credentials**

  * `POST /v1/credentials` — создать/обновить секрет (валидация: длина, алфавит, expires\_at ≥ now, env в whitelist).
  * `GET /v1/credentials` — список с фильтрами `provider_id`, `env`, `tag`, `expiring_in_days`.
  * `GET /v1/credentials/{id}` — карточка (маскированное значение + метаданные).
  * `POST /v1/credentials/{id}:reveal` — получить ПОЛНОЕ значение (по ролям/скоупам; аудит обязателен).
  * `POST /v1/credentials/{id}:revoke` — пометить как отозванный.
  * `POST /v1/credentials/{id}:rotate` — зафиксировать новую версию (опционально хранить версионирование).

* **App Tokens**

  * `POST /v1/app-tokens` — выпуск сервисного токена (возврат только при создании, далее — hash).
  * `GET /v1/app-tokens` — список (для админа).
  * `POST /v1/app-tokens/{id}:revoke` — отзыв.

* **Ops**

  * `GET /healthz` — liveness.
  * `GET /readyz` — проверка подключения к БД/миграций.
  * `GET /metrics` — метрики (если включим).
  * `GET /v1/audit` — аудит (фильтры: actor, action, target, date range).

**Единый формат ошибок:**
`{ "error": { "code": "VALIDATION_FAILED", "message": "env must be one of [dev,staging,prod]", "details": {...} }, "request_id": "..." }`

## 6) Валидация и правила

* `provider.name`: `^[A-Za-z0-9 _-]{2,64}$`, уникально (case-insensitive).
* `credential.key_name`: `^[A-Z0-9_]{3,64}$` (как ENV-переменные).
* `credential.value`: минимальная длина 8; хранение **зашифрованным** (в SQLite — поле BLOB; ключ шифрования — в переменной окружения).
* `expires_at`: если задан — должен быть в будущем.
* `env`: `dev|staging|prod` (позже — кастомные).
* `reveal` доступен только для ролей/скоупов, каждый reveal логируется.

## 7) Метрики и SLO

* **Метрики:**

  * `requests_total` с лейблами `route`, `status`.
  * `reveal_total` и `reveal_denied_total`.
  * `credentials_expiring_total` (гейдж по окнам 7/14/30 дней).
  * `db_latency_seconds` (summary/histogram).
* **SLO:** p99 latency < 100ms на локальных сценариях, ошибка валидации < 1%, нулевой процент «потерянных» аудитов.

## 8) Нефункциональные моменты

* **Безопасность:** защита от логирования секретов (маскирование в логах и ответах), заголовок `X-Request-ID`, rate-limit (по IP и/или по токену — можно встроить простой токен-бакет в middleware).
* **Хранение:** SQLite с `WAL`, `foreign_keys=ON`, `busy_timeout`.
* **Инициализация:** первый старт создаёт админ-пользователя/токен по env.
* **Backups:** простой бэкап файла БД (cron/скрипт); опционально — экспорт в зашифрованный JSON.
