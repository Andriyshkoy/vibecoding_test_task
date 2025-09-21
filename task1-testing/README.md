# Task 1 – Testing Suite

## Running the tests

```bash
pytest task1-testing --asyncio-mode=auto --cov=app/src --cov=search_normalizer --cov=search_requester --cov=search_responder --cov-report=term-missing
```

All dependencies are pure Python and the suite uses in-memory fakes, so no services need to be started in advance.

## Suite layout

- `unit/` – fast unit coverage for configuration, repositories, services, messaging, Kafka helpers, parsers, persistence and the async processors.
- `integration/` – FastAPI route coverage with dependency overrides verifying HTTP contracts and error mapping.
- `performance/` – high-volume parser benchmark ensuring the Yandex XML parser scales linearly for large payloads.

Each directory is self-contained; feel free to run a subset, e.g. `pytest task1-testing/unit` while iterating.
