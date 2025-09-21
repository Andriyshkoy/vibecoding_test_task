from __future__ import annotations

from typing import Any
from unittest.mock import patch

from api.app.models import LLMSpellcheckStage, SearchStage
from api.app.models.enums import LLMMode, LLMProvider, SearchEngine
from api.app.services.exceptions import LLMStageNotFoundError, StageNotFoundError
from api.app.services.tasks import SpellcheckTaskService

from task_1_testing_utils import DummyAsyncSession, DummyUnitOfWork, build_uow_factory, run_async


class FakeProducer:
    def __init__(self) -> None:
        self.payloads: list[dict[str, Any]] = []

    async def send_task_created(self, payload: dict[str, Any]) -> None:
        self.payloads.append(payload)


class BaseRepo:
    stage: Any | None = None

    def __init__(self, _session: DummyAsyncSession) -> None:
        self.session = _session

    async def get_by_slug(self, slug: str) -> Any | None:
        if self.stage and self.stage.slug == slug:
            return self.stage
        return None


class SearchStageRepo(BaseRepo):
    pass


class LLMStageRepo(BaseRepo):
    pass


class TaskRepo:
    def __init__(self, session: DummyAsyncSession) -> None:
        self.session = session
        self.tasks: list[Any] = []

    async def add(self, task: Any) -> Any:
        self.session.add(task)
        self.tasks.append(task)
        await self.session.flush()
        return task


class SearchRequestRepo:
    def __init__(self, session: DummyAsyncSession) -> None:
        self.session = session
        self.requests: list[Any] = []

    async def add_many(self, requests: list[Any]) -> list[Any]:
        for item in requests:
            self.session.add(item)
            self.requests.append(item)
        await self.session.flush()
        return list(requests)


def _service_with_stage(stage: SearchStage | None, llm_stage: LLMSpellcheckStage | None):
    session = DummyAsyncSession()
    uow = DummyUnitOfWork(session)
    factory = build_uow_factory(uow)
    producer = FakeProducer()
    service = SpellcheckTaskService(factory, producer)
    SearchStageRepo.stage = stage
    LLMStageRepo.stage = llm_stage
    return service, producer


def _make_stage() -> SearchStage:
    stage = SearchStage(
        name="Main",
        slug="search",
        engine=SearchEngine.YANDEX,
        query_templates=["find <query>", "<query> tips"],
        description="",
        credentials={"api_key": "k"},
    )
    stage.id = 1
    return stage


def _make_llm() -> LLMSpellcheckStage:
    stage = LLMSpellcheckStage(
        name="LLM",
        slug="llm",
        provider=LLMProvider.OPENAI,
        model="gpt-4",
        mode=LLMMode.SINGLE,
        settings={},
    )
    stage.id = 2
    return stage


def test_create_task_success_flow() -> None:
    service, producer = _service_with_stage(_make_stage(), _make_llm())
    with patch("api.app.services.tasks.SearchStageRepository", SearchStageRepo), patch(
        "api.app.services.tasks.LLMStageRepository", LLMStageRepo
    ), patch("api.app.services.tasks.SpellcheckTaskRepository", TaskRepo), patch(
        "api.app.services.tasks.SearchRequestRepository", SearchRequestRepo
    ):
        task = run_async(
            service.create_task(
                query="hello",
                search_stage_slug="search",
                llm_stage_slug="llm",
            )
        )

    assert task.trace_id
    assert producer.payloads
    payload = producer.payloads[0]
    assert payload["query"] == "hello"
    assert payload["search_request_ids"]
    assert len(payload["search_request_ids"]) == 2


def test_create_task_missing_search_stage() -> None:
    service, _producer = _service_with_stage(None, _make_llm())
    with patch("api.app.services.tasks.SearchStageRepository", SearchStageRepo), patch(
        "api.app.services.tasks.LLMStageRepository", LLMStageRepo
    ), patch("api.app.services.tasks.SpellcheckTaskRepository", TaskRepo), patch(
        "api.app.services.tasks.SearchRequestRepository", SearchRequestRepo
    ):
        try:
            run_async(
                service.create_task(
                    query="hello",
                    search_stage_slug="search",
                    llm_stage_slug="llm",
                )
            )
        except StageNotFoundError:
            pass
        else:  # pragma: no cover - defensive
            raise AssertionError("StageNotFoundError expected")


def test_create_task_missing_llm_stage() -> None:
    service, _producer = _service_with_stage(_make_stage(), None)
    with patch("api.app.services.tasks.SearchStageRepository", SearchStageRepo), patch(
        "api.app.services.tasks.LLMStageRepository", LLMStageRepo
    ), patch("api.app.services.tasks.SpellcheckTaskRepository", TaskRepo), patch(
        "api.app.services.tasks.SearchRequestRepository", SearchRequestRepo
    ):
        try:
            run_async(
                service.create_task(
                    query="hello",
                    search_stage_slug="search",
                    llm_stage_slug="llm",
                )
            )
        except LLMStageNotFoundError:
            pass
        else:  # pragma: no cover - defensive
            raise AssertionError("LLMStageNotFoundError expected")


def test_build_search_requests_replaces_placeholder() -> None:
    service, _producer = _service_with_stage(_make_stage(), _make_llm())
    requests = service._build_search_requests(
        task_id=1,
        stage_id=2,
        query="world",
        templates=["<query>", "prefix <query> suffix"],
    )

    assert requests[0].rendered_query == "world"
    assert "world" in requests[1].rendered_query
