from __future__ import annotations

from dataclasses import dataclass
from typing import Any
from unittest.mock import patch

from api.app.models.enums import LLMMode, LLMProvider, SearchEngine
from api.app.services.exceptions import StageAlreadyExistsError
from api.app.services.stages import LLMStageService, SearchStageService

from task_1_testing_utils import DummyAsyncSession, DummyUnitOfWork, build_uow_factory, run_async


@dataclass
class MemoryRepo:
    existing: dict[str, Any]

    def __init__(self, _session: DummyAsyncSession) -> None:
        self._data: dict[str, Any] = dict(self.existing)

    async def add(self, item: Any) -> Any:
        item.id = len(self._data) + 1
        self._data[item.slug] = item
        return item

    async def get_by_slug(self, slug: str) -> Any | None:
        return self._data.get(slug)


class SearchRepo(MemoryRepo):
    existing: dict[str, Any] = {}


class LLMRepo(MemoryRepo):
    existing: dict[str, Any] = {}


def _service(service_cls, repo_cls):
    session = DummyAsyncSession()
    uow = DummyUnitOfWork(session)
    factory = build_uow_factory(uow)
    return service_cls(factory), repo_cls


def test_search_stage_service_creates_stage() -> None:
    service, repo_cls = _service(SearchStageService, SearchRepo)
    with patch("api.app.services.stages.SearchStageRepository", repo_cls):
        stage = run_async(
            service.create(
                name="Main",
                slug="main",
                engine=SearchEngine.YANDEX,
                query_templates=["<query>"],
                description="desc",
                credentials={"api_key": "secret"},
            )
        )

    assert stage.slug == "main"
    assert stage.credentials["api_key"] == "secret"


def test_search_stage_service_duplicate_slug_raises() -> None:
    SearchRepo.existing = {"main": type("Stage", (), {"slug": "main"})()}
    service, repo_cls = _service(SearchStageService, SearchRepo)
    with patch("api.app.services.stages.SearchStageRepository", repo_cls):
        try:
            run_async(
                service.create(
                    name="Main",
                    slug="main",
                    engine=SearchEngine.YANDEX,
                    query_templates=["<query>"],
                )
            )
        except StageAlreadyExistsError:
            pass
        else:  # pragma: no cover - defensive
            raise AssertionError("expected StageAlreadyExistsError")
    SearchRepo.existing = {}


def test_llm_stage_service_creates_stage() -> None:
    service, repo_cls = _service(LLMStageService, LLMRepo)
    with patch("api.app.services.stages.LLMStageRepository", repo_cls):
        stage = run_async(
            service.create(
                name="LLM",
                slug="llm",
                provider=LLMProvider.OPENAI,
                model="gpt-4",
                api_key="secret",
                mode=LLMMode.LABEL,
                settings={"max_tokens": 256},
            )
        )

    assert stage.slug == "llm"
    assert stage.mode == LLMMode.LABEL
    assert stage.settings == {"max_tokens": 256}
