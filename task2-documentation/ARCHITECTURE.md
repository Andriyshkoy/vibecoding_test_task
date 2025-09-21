# Architecture & Data Flow

This document explains how the Query LLM Normalizer platform fits together: the responsibilities of each service, how data moves through the system, and what to expect from the database and messaging contracts.

---

## Components at a Glance

| Component | Location | Purpose | External Dependencies |
| --- | --- | --- | --- |
| **API** | `src/api/app` | FastAPI service that exposes health checks, stage management, and spellcheck task creation. | PostgreSQL (asyncpg), Kafka broker |
| **Search Requester** | `src/search_requester` | Consumes task events, renders search queries, submits them to Yandex Search async API, and updates task/search statuses. | Kafka, PostgreSQL, Yandex Search API |
| **Search Responder** | `src/search_responder` | Listens for submission confirmations, polls Yandex operations until results are ready, records raw payloads, and emits response events. | Kafka, PostgreSQL, Yandex Operation API |
| **Search Normalizer** | `src/search_normalizer` | Persists raw search payloads, parses them into structured records, synthesises LLM prompts, and publishes prompt-ready events. | Kafka, PostgreSQL |
| **PostgreSQL** | external | Stores canonical state for stages, tasks, search requests/responses, prompts, and LLM exchanges. | Persistent volume |
| **Kafka / Redpanda** | external | Transports events between services; supports backpressure and replay. | Durable log |
| **Downstream LLM workers** | (future) | Not included in this repo. Would consume `spellcheck.prompts`, call the configured LLM provider, and write results back via yet-to-be-implemented services. | Depends on provider |

All Python services share a single dependency footprint defined in `app/requirements.txt`. Each worker uses Pydantic settings, SQLAlchemy 2.0 async ORM, aiokafka clients, and httpx where HTTP calls are necessary.

---

## Visual Overview

### Component Relationships

```mermaid
graph LR
    subgraph Clients
        U[Operator / API Client]
    end

    subgraph Platform Services
        API[(FastAPI Service)]
        SRQ[Search Requester]
        SRP[Search Responder]
        SNR[Search Normalizer]
    end

    subgraph Infrastructure
        PG[(PostgreSQL)]
        KAF[(Kafka / Redpanda)]
    end

    subgraph External APIs
        YA1[Yandex Search Async]
        YA2[Yandex Operation API]
        LLM[Downstream LLM Worker]
    end

    U --> API
    API --> PG
    API -- publish --> KAF
    API -- configure --> SRQ

    SRQ --> PG
    SRQ --> YA1
    SRQ -- events --> KAF

    SRP --> PG
    SRP --> YA2
    SRP -- events --> KAF

    SNR --> PG
    SNR -- prompts --> KAF
    SNR -.-> LLM

    KAF -.tasks.-> SRQ
    KAF -.submissions.-> SRP
    KAF -.responses.-> SNR
    KAF -.prompts.-> LLM
```

### Sequence: Spellcheck Task Lifecycle

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant PG as PostgreSQL
    participant KAF as Kafka
    participant SRQ as Search Requester
    participant YA as Yandex APIs
    participant SRP as Search Responder
    participant SNR as Search Normalizer
    participant LLM as Downstream LLM

    Client->>API: POST /api/tasks (query, stage slugs)
    API->>PG: Insert SpellcheckTask + SearchRequests
    API->>KAF: Publish spellcheck.tasks
    KAF-->>SRQ: Deliver task event
    SRQ->>PG: Load stage + requests
    SRQ->>YA: Submit rendered queries
    YA-->>SRQ: Operation IDs
    SRQ->>PG: Update requests (WAITING)
    SRQ->>KAF: Publish spellcheck.search.requests
    KAF-->>SRP: Deliver submission event
    SRP->>PG: Load stage + request
    loop Poll until done
        SRP->>YA: GET operation status
        YA-->>SRP: Pending/done payload
    end
    SRP->>PG: Persist raw response (RECEIVED)
    SRP->>KAF: Publish spellcheck.search.responses
    KAF-->>SNR: Deliver response event
    SNR->>PG: Parse & store structured data
    SNR->>PG: Create SpellcheckPrompt (PROMPTING)
    SNR->>KAF: Publish spellcheck.prompts
    KAF-->>LLM: Provide prompt payload
```

### Spellcheck Task State Machine

```mermaid
stateDiagram-v2
    [*] --> pending
    pending --> searching: Search requester submitted request(s)
    searching --> parsing: Search responder received response
    parsing --> prompting: Normalizer built prompt
    prompting --> llm_call: (future) LLM invocation started
    llm_call --> done: (future) LLM succeeded

    pending --> failed: Error (stage missing, etc.)
    searching --> failed: Submission failure
    parsing --> failed: Parsing failure
    prompting --> failed: Prompt assembly failure
```


---

## End-to-End Workflow

1. **Stage configuration**
   - Operators create `SearchStage` and `LLMSpellcheckStage` records via the API.
   - Search stages define the external engine (`yandex` today), credential blob, and query templates containing the `<query>` placeholder that will be substituted at runtime.
   - LLM stages capture provider metadata (OpenAI/Azure/Yandex/custom), including model name, optional API endpoint, and mode (`single` or `label`).

2. **Spellcheck task creation**
   - Clients POST to `/api/tasks` with a raw query and stage slugs.
   - The API validates that both stages exist, persists a `SpellcheckTask` (status `pending`), materialises `SearchRequest` rows for each template, and emits a Kafka event on `spellcheck.tasks`.

3. **Search submission**
   - The search requester consumes the task event, loads the stage and search requests, and submits each rendered query to the Yandex Search async endpoint.
   - Successful submissions capture external request IDs, set search requests to `waiting`, promote the task status to `searching`, and publish a message to `spellcheck.search.requests` for each request.
   - Failures (missing API key, network errors) mark individual search requests and the parent task as `failed` with diagnostic reasons.

4. **Search response polling**
   - The search responder consumes submission events and polls the Yandex operations API until the `done` flag is true or a timeout occurs.
   - Upon success it stores timing metadata, keeps raw XML (base64 encoded by Yandex) in PostgreSQL, marks the search request as `received`, optionally moves the task to `parsing`, and emits a `spellcheck.search.responses` event containing the raw payload.

5. **Normalization & prompt preparation**
   - The search normalizer decodes raw XML, parses it with the Yandex-specific parser, persists a rich hierarchy of results (documents, passages, related queries, misspell rules), and marks the search request as `parsed`.
   - Once all search requests for a task are parsed (or failed), the normalizer compiles a prompt payload aggregating unique URLs, passages, and suggestions (misspell and reask hints). A deterministic SHA-256 hash prevents duplicate prompts.
   - A `SpellcheckPrompt` row is created/updated, the task status advances to `prompting`, and an event is published to `spellcheck.prompts` for downstream LLM processing.

6. **(Future) LLM call & completion**
   - The pipeline stops here in the current code base. Additional services are expected to consume the prompt topic, call the configured LLM, persist LLM outputs, and transition tasks to `llm_call` / `done` statuses.

---

## State Machines

### Spellcheck Tasks

| Status | Set by | Meaning |
| --- | --- | --- |
| `pending` | API | Task accepted but no external work started. |
| `searching` | Search requester | At least one search request submitted successfully. |
| `parsing` | Search responder | Raw search response received; normalization pending. |
| `prompting` | Search normalizer | Prompt ready and published to Kafka. |
| `llm_call` | *(unused yet)* | Placeholder for future LLM invocation stage. |
| `done` | *(unused yet)* | Placeholder for pipeline completion. |
| `failed` | Search requester/responder/normalizer | Fatal error; `failed_reason` recorded. |

### Search Requests

| Status | Set by | Meaning |
| --- | --- | --- |
| `created` | API | Request stub created with template substitution. |
| `waiting` | Search requester | Submitted to the search engine; awaiting response. |
| `received` | Search responder | Raw response obtained. |
| `parsed` | Search normalizer | Data persisted into structured tables. |
| `failed` | Any worker | Submission or parsing failure. |

---

## Database Schema Highlights

The Alembic migration (`80fd36aba4e0_create_pipeline_models.py`) creates the following core tables:

- **`search_stages`** — Engine configuration: name, slug, engine enum (`yandex`), query templates (PostgreSQL `ARRAY`), free-form description, and credential JSON.
- **`llm_spellcheck_stages`** — LLM configuration: slug, provider (`openai`, `azure_openai`, `yandex_gpt`, `custom`), model name, optional API credentials, system prompt, mode, and JSON settings.
- **`spellcheck_tasks`** — One row per user query. Tracks linked stage IDs, status, trace identifier (hex UUID), timestamps, and failure reason.
- **`search_requests`** — One per template variant. Records the rendered query, linkage to the stage and task, status transitions, external request IDs, and timing metadata.
- **`search_raw_responses` / `search_parsed_responses`** — Persist the raw XML returned by Yandex and the normalized structured interpretation. Parsed rows include rich metadata (reqid, timing, request parameters, misspell hints).
- **`search_results` plus child tables (`search_result_passages`, `search_result_properties`, `search_result_sitelinks`)** — Hierarchical decomposition of SERP items with passages, arbitrary key/value properties, and sitelinks.
- **`search_response_related_items`, `search_response_found`, `search_response_misspell_rules`, `search_response_elements`** — Additional structures for related queries, aggregated counts, misspell rules, and special response fragments (e.g. `reask`).
- **`spellcheck_prompts`** — Prompt payloads per task and LLM stage, including readiness flag and SHA-256 hash to deduplicate recalculations.
- **`llm_requests`, `llm_responses`, `spellchecked_variants`** — Future-facing tables for capturing outbound LLM calls and their outputs. The current pipeline does not populate them yet, but they define the target data model.

All tables inherit from a `PreBase` mixin that provides `id` primary key and `created_at` timestamp. Relationships use cascading deletes so a task purge clears dependent records automatically.

---

## Kafka Topics & Payloads

| Topic | Produced by | Consumed by | Payload Shape |
| --- | --- | --- | --- |
| `spellcheck.tasks` | API (`SpellcheckTaskService`) | Search requester | ```json
{ "task_id": 123,
  "trace_id": "...",
  "query": "превет мир",
  "search_stage": "yandex-default",
  "llm_stage": "gpt4-spellcheck",
  "search_request_ids": [10, 11],
  "created_at": "2025-09-16T15:53:00Z" }
``` |
| `spellcheck.search.requests` | Search requester | Search responder | ```json
{ "trace_id": "...",
  "task_id": 123,
  "search_request_id": 10,
  "search_stage": "yandex-default",
  "engine": "yandex",
  "external_request_id": "operation-id",
  "sent_at": "2025-09-16T15:53:05Z" }
``` |
| `spellcheck.search.responses` | Search responder | Search normalizer | ```json
{ "trace_id": "...",
  "task_id": 123,
  "search_request_id": 10,
  "search_stage": "yandex-default",
  "engine": "yandex",
  "external_request_id": "operation-id",
  "received_at": "2025-09-16T15:53:40Z",
  "raw_xml": "<base64 or xml>",
  "metadata": { "operation": { ... } } }
``` |
| `spellcheck.prompts` | Search normalizer | *(Future LLM worker)* | ```json
{ "trace_id": "...",
  "task_id": 123,
  "llm_stage": "gpt4-spellcheck",
  "prompt_id": 5,
  "prompt_hash": "sha256...",
  "prompt": { "query": "превет мир", "docs": [...], "suggestions": {...}, "config": {...} },
  "ready_at": "2025-09-16T15:54:10Z" }
``` |

Values are JSON-serialised via `aiokafka` helper functions. Timestamps are ISO 8601 strings (UTC). All payloads include the `trace_id` to correlate events across topics.

---

## External Integrations

- **Yandex Search Async API** (`https://searchapi.api.cloud.yandex.net/v2/web/searchAsync`)
  - Called by the search requester with payload:
    ```json
    {
      "query": {"searchType": "SEARCH_TYPE_RU", "queryText": "..."},
      "region": "225"
    }
    ```
  - Requires `Api-Key` header sourced from the search stage credentials.
  - Returns an operation ID consumed later by the responder.

- **Yandex Operation API** (`https://operation.api.cloud.yandex.net/operations/{id}`)
  - Polled by the search responder until `done` is true.
  - Returns base64-encoded raw search data (`response.rawData`).

- **Kafka / Redpanda**
  - All producers use `send_and_wait` to ensure delivery. Consumers run in infinite loops with manual commits and retry backoff to preserve ordering and at-least-once guarantees.

- **PostgreSQL**
  - SQLAlchemy async sessions are wrapped in a small Unit-of-Work helper (`api.app.db.uow.UnitOfWork`) to simplify transactional boundaries in services.

---

## Deployment Considerations

- **Docker images** — The root `Dockerfile` builds the API image. Worker containers reuse `Dockerfile.search-requester`, which installs the same dependencies and runs `python -m <service>.main` as the entrypoint.
- **Configuration** — All services rely on environment variables; mount matching `.env` files or inject secrets at runtime. Credentials for Yandex should be stored securely (e.g. Docker secrets or Vault) rather than plain text in production.
- **Scaling** — Kafka consumer groups allow horizontal scaling of workers. Ensure idempotency: search requester handles duplicates by skipping non-`created` requests; the normalizer deduplicates prompts via hash; responders skip requests not in `waiting` state.
- **Observability** — Logging defaults to `INFO`. Integrate with structured logging or metrics export by extending the respective `main.py` modules. Since aiokafka clients already expose metrics endpoints, you can attach Prometheus exporters if required.

---

## Future Work Hooks

The repository already defines ORM models for LLM requests/responses and prompt variants. Implementing the remaining pipeline would involve:

1. Adding a Kafka consumer on `spellcheck.prompts` that calls the configured LLM provider (OpenAI, Azure, etc.), writes entries into `llm_requests`, `llm_responses`, and `spellchecked_variants`, and advances task statuses to `llm_call` then `done`.
2. Exposing read APIs for task status, parsed search data, and prompt execution results.
3. Hardening retries and circuit breaking around the Yandex APIs and LLM providers.
4. Introducing observability (structured logs, metrics, tracing) across all services for production readiness.
