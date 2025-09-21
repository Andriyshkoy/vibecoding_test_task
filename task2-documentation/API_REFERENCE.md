# API Reference

The FastAPI service listens on port 8000 by default (overridden via `uvicorn` options). All endpoints accept and return JSON. No authentication or rate limiting is enforced yet.

- Base URL: `http://localhost:8000`
- OpenAPI UI: `http://localhost:8000/docs`
- All timestamps are UTC ISO 8601 strings.
- Error responses follow FastAPI's standard shape: `{ "detail": "message" }`.

---

## Health

### `GET /api/health`

Simple liveness probe.

- **Response 200**
  ```json
  { "status": "ok" }
  ```

### `GET /api/health/db`

Verifies database connectivity by issuing `SELECT 1`.

- **Response 200**
  ```json
  { "status": "ok", "db": "ok" }
  ```

- **Response 500**
  - Indicates the database is unreachable or the query failed. The detail string originates from SQLAlchemy.

---

## Search Stage Management

### `POST /api/search-stages`

Registers a new search stage configuration. Slug uniqueness is enforced.

- **Request Body**
  ```json
  {
    "name": "Yandex default",
    "slug": "yandex-default",
    "engine": "yandex",
    "query_templates": ["<query>", "как <query>"],
    "description": "Optional human-friendly summary",
    "credentials": { "api_key": "YA_API_KEY" }
  }
  ```

  | Field | Type | Description |
  | --- | --- | --- |
  | `name` | string | Display name (unique). |
  | `slug` | string | URL-friendly identifier (unique). |
  | `engine` | enum (`yandex`) | Search engine backend. |
  | `query_templates` | array of strings | Templates containing the `<query>` placeholder. |
  | `description` | string (optional) | Free-form notes. |
  | `credentials` | object (optional) | Engine-specific secret payload (API keys, region overrides, etc.). |

- **Response 201**
  ```json
  {
    "id": 1,
    "name": "Yandex default",
    "slug": "yandex-default",
    "engine": "yandex",
    "query_templates": ["<query>", "как <query>"],
    "description": "Optional human-friendly summary",
    "credentials": { "api_key": "YA_API_KEY" },
    "created_at": "2025-09-16T13:53:00.123456+00:00"
  }
  ```

- **Response 409**
  ```json
  { "detail": "Search stage with slug 'yandex-default' already exists" }
  ```

- **Response 422**
  - Validation error (e.g. missing slug or empty template list). FastAPI returns a structured validation error array.

---

## LLM Stage Management

### `POST /api/llm-stages`

Registers metadata for a spellcheck LLM stage. Slug uniqueness is enforced.

- **Request Body**
  ```json
  {
    "name": "GPT-4 Spellcheck",
    "slug": "gpt4-spellcheck",
    "provider": "openai",
    "model": "gpt-4-turbo",
    "api_key": "sk-...",
    "api_url": "https://api.openai.com/v1",
    "system_prompt": "You are a spellchecking assistant...",
    "mode": "single",
    "settings": {
      "max_tokens": 512
    }
  }
  ```

  | Field | Type | Description |
  | --- | --- | --- |
  | `name` | string | Display name (unique). |
  | `slug` | string | URL-friendly identifier (unique). |
  | `provider` | enum (`openai`, `azure_openai`, `yandex_gpt`, `custom`) | LLM vendor. |
  | `model` | string | Model identifier understood by the provider. |
  | `api_key` | string (optional) | Credentials for outbound requests. |
  | `api_url` | string (optional) | Override endpoint; defaults to provider defaults if omitted. |
  | `system_prompt` | string (optional) | Prompt prefix inserted by downstream services. |
  | `mode` | enum (`single`, `label`) | Output mode expected by downstream consumers. |
  | `settings` | object (optional) | Provider-specific configuration blob. |

- **Response 201**
  ```json
  {
    "id": 2,
    "name": "GPT-4 Spellcheck",
    "slug": "gpt4-spellcheck",
    "provider": "openai",
    "model": "gpt-4-turbo",
    "api_key": "sk-...",
    "api_url": "https://api.openai.com/v1",
    "system_prompt": "You are a spellchecking assistant...",
    "mode": "single",
    "settings": {"max_tokens": 512},
    "created_at": "2025-09-16T13:55:33.000000+00:00"
  }
  ```

- **Response 409**
  ```json
  { "detail": "LLM stage with slug 'gpt4-spellcheck' already exists" }
  ```

- **Response 422**
  - Validation error (e.g. unsupported provider value, missing model).

---

## Spellcheck Tasks

### `POST /api/tasks`

Creates a spellcheck task, ensuring both the search and LLM stages exist. The API immediately emits a Kafka event for downstream processing.

- **Request Body**
  ```json
  {
    "query": "превет мир",
    "search_stage": "yandex-default",
    "llm_stage": "gpt4-spellcheck"
  }
  ```

  | Field | Type | Description |
  | --- | --- | --- |
  | `query` | string | User query to normalise/spellcheck. Must be non-empty. |
  | `search_stage` | string | Slug of the previously created search stage. |
  | `llm_stage` | string | Slug of the previously created LLM stage. |

- **Response 201**
  ```json
  {
    "id": 42,
    "trace_id": "9d5e8b5f8e31463f9ca7e53da0fd67c9",
    "status": "pending",
    "created_at": "2025-09-16T14:00:12.987654+00:00"
  }
  ```

- **Response 404** (search stage missing)
  ```json
  { "detail": "Search stage 'yandex-default' not found" }
  ```

- **Response 404** (LLM stage missing)
  ```json
  { "detail": "LLM stage 'gpt4-spellcheck' not found" }
  ```

- **Response 422**
  - Validation error (e.g. empty query string).

The API does not currently expose read endpoints for tasks or stages. Operators must query PostgreSQL directly or extend the service with additional routes if runtime introspection is required.

---

## Error Handling Summary

| Scenario | HTTP Status | Detail |
| --- | --- | --- |
| Duplicate slug (search/LLM stage) | 409 | `{ "detail": "... already exists" }` |
| Missing stage reference when creating a task | 404 | `{ "detail": "... not found" }` |
| Validation failure | 422 | FastAPI validation error array. |
| Unexpected exceptions | 500 | Standard FastAPI error response; check logs for stack traces. |

---

## Example Session

1. Check health: `GET /api/health`
2. Create a search stage.
3. Create an LLM stage.
4. Submit a task.

Refer to the main [README](README.md#examples) for end-to-end shell examples and Kafka inspection commands.

