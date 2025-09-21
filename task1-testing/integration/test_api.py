from __future__ import annotations

from contextlib import contextmanager
from datetime import UTC, datetime
from types import SimpleNamespace
from typing import Any, Callable
from unittest.mock import patch

from fastapi.testclient import TestClient

from api.app.db.deps import get_db
from api.app.dependencies import (
    get_llm_stage_service,
    get_search_stage_service,
    get_task_service,
)
from api.app.main import create_app
from api.app.models.enums import LLMMode, LLMProvider, SearchEngine, TaskStatus
from api.app.services.exceptions import LLMStageNotFoundError, StageAlreadyExistsError, StageNotFoundError


class FakeProducer:
    def __init__(self, *_, **__):
        self.last_payload: dict[str, Any] | None = None

    async def start(self) -> None:  # pragma: no cover - lifecycle only
        return None

    async def stop(self) -> None:  # pragma: no cover - lifecycle only
        return None

    async def send_task_created(self, payload: dict[str, Any]) -> None:  # pragma: no cover
        self.last_payload = payload


@contextmanager
def app_with_overrides(overrides: dict[Callable[..., Any], Callable[..., Any]]):
    with patch("api.app.main.TaskProducer", FakeProducer):
        app = create_app()
        for dependency, override in overrides.items():
            app.dependency_overrides[dependency] = override
        try:
            yield app
        finally:
            app.dependency_overrides.clear()


def test_health_endpoints() -> None:
    class FakeDB:
        def __init__(self) -> None:
            self.executed = False

        async def execute(self, _stmt) -> None:
            self.executed = True

    db_instances: list[FakeDB] = []

    async def override_db():
        db = FakeDB()
        db_instances.append(db)
        yield db

    with app_with_overrides({get_db: override_db}) as app:
        with TestClient(app) as client:
            assert client.get("/api/health").json() == {"status": "ok"}
            assert client.get("/api/health/db").json()["db"] == "ok"

    assert db_instances and db_instances[0].executed


def test_create_search_stage_success() -> None:
    captured: dict[str, Any] = {}

    class Service:
        async def create(self, **kwargs):
            captured.update(kwargs)
            return SimpleNamespace(
                id=1,
                name=kwargs["name"],
                slug=kwargs["slug"],
                engine=kwargs["engine"],
                query_templates=list(kwargs["query_templates"]),
                description=kwargs.get("description"),
                credentials=kwargs.get("credentials", {}),
                created_at=datetime.now(UTC),
            )

    def override():
        return Service()

    payload = {
        "name": "Stage",
        "slug": "stage",
        "engine": SearchEngine.YANDEX,
        "query_templates": ["<query>"],
        "credentials": {"api_key": "k"},
    }

    with app_with_overrides({get_search_stage_service: override}) as app:
        with TestClient(app) as client:
            response = client.post("/api/search-stages", json=payload)
    assert response.status_code == 201
    data = response.json()
    assert data["slug"] == "stage"
    assert captured["credentials"] == {"api_key": "k"}


def test_create_search_stage_conflict() -> None:
    class Service:
        async def create(self, **_: Any):
            raise StageAlreadyExistsError("duplicate")

    def override():
        return Service()

    with app_with_overrides({get_search_stage_service: override}) as app:
        with TestClient(app) as client:
            response = client.post(
                "/api/search-stages",
                json={
                    "name": "Stage",
                    "slug": "stage",
                    "query_templates": ["<query>"],
                },
            )
    assert response.status_code == 409


def test_create_llm_stage_success() -> None:
    class Service:
        async def create(self, **kwargs):
            return SimpleNamespace(
                id=42,
                created_at=datetime.now(UTC),
                **kwargs,
            )

    def override():
        return Service()

    with app_with_overrides({get_llm_stage_service: override}) as app:
        with TestClient(app) as client:
            response = client.post(
                "/api/llm-stages",
                json={
                    "name": "LLM",
                    "slug": "llm",
                    "provider": LLMProvider.OPENAI,
                    "model": "gpt-4",
                    "mode": LLMMode.SINGLE,
                },
            )
    assert response.status_code == 201
    assert response.json()["slug"] == "llm"


def test_create_task_success() -> None:
    class Service:
        async def create_task(self, **kwargs):
            return SimpleNamespace(
                id=7,
                trace_id="trace",
                status=TaskStatus.PENDING,
                created_at=datetime.now(UTC),
            )

    def override():
        return Service()

    overrides = {get_task_service: override}
    with app_with_overrides(overrides) as app:
        with TestClient(app) as client:
            response = client.post(
                "/api/tasks",
                json={
                    "query": "hello",
                    "search_stage": "stage",
                    "llm_stage": "llm",
                },
            )
    assert response.status_code == 201
    assert response.json()["trace_id"] == "trace"


def test_create_task_missing_stage() -> None:
    class Service:
        async def create_task(self, **kwargs):
            raise StageNotFoundError("no stage")

    def override():
        return Service()

    overrides = {get_task_service: override}
    with app_with_overrides(overrides) as app:
        with TestClient(app) as client:
            response = client.post(
                "/api/tasks",
                json={
                    "query": "hello",
                    "search_stage": "missing",
                    "llm_stage": "llm",
                },
            )
    assert response.status_code == 404


def test_create_task_missing_llm_stage() -> None:
    class Service:
        async def create_task(self, **kwargs):
            raise LLMStageNotFoundError("no llm")

    async def override():
        return Service()

    overrides = {get_task_service: override}
    with app_with_overrides(overrides) as app:
        with TestClient(app) as client:
            response = client.post(
                "/api/tasks",
                json={
                    "query": "hello",
                    "search_stage": "stage",
                    "llm_stage": "missing",
                },
            )
    assert response.status_code == 404
