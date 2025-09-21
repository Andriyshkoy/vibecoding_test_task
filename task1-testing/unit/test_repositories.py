from __future__ import annotations

from api.app.models import LLMSpellcheckStage, SearchRequest, SearchStage, SpellcheckTask
from api.app.models.enums import LLMProvider, SearchEngine, TaskStatus
from api.app.repositories import (
    LLMStageRepository,
    SearchRequestRepository,
    SearchStageRepository,
    SpellcheckTaskRepository,
)

from task_1_testing_utils import DummyAsyncSession, StubAsyncResult, run_async


class RecordingSession(DummyAsyncSession):
    def __init__(self) -> None:
        super().__init__()
        self.result: object | None = None
        self.last_stmt = None

    async def execute(self, stmt):
        self.last_stmt = stmt
        return StubAsyncResult(self.result)

    async def get(self, model, ident):  # pragma: no cover - not used here
        return None


def _search_stage() -> SearchStage:
    stage = SearchStage(
        name="Test",
        slug="test",
        engine=SearchEngine.YANDEX,
        query_templates=["<query>"],
        description=None,
        credentials={},
    )
    return stage


def _llm_stage() -> LLMSpellcheckStage:
    stage = LLMSpellcheckStage(
        name="LLM",
        slug="llm",
        provider=LLMProvider.OPENAI,
        model="gpt-4",
        settings={},
    )
    return stage


def test_search_stage_repository_add_and_get() -> None:
    session = RecordingSession()
    repo = SearchStageRepository(session)
    stage = _search_stage()
    run_async(repo.add(stage))
    assert session.added[0] is stage
    assert session.flushed == 1

    session.result = stage
    found = run_async(repo.get_by_slug("test"))
    assert found is stage
    assert "search_stages" in str(session.last_stmt)


def test_llm_stage_repository_add_and_get() -> None:
    session = RecordingSession()
    repo = LLMStageRepository(session)
    stage = _llm_stage()
    run_async(repo.add(stage))
    assert session.added[0] is stage

    session.result = stage
    found = run_async(repo.get_by_slug("llm"))
    assert found is stage
    assert "llm_spellcheck_stages" in str(session.last_stmt)


def test_spellcheck_task_repository_add_and_lookup() -> None:
    session = RecordingSession()
    repo = SpellcheckTaskRepository(session)
    task = SpellcheckTask(
        query="hello",
        status=TaskStatus.PENDING,
        search_stage_id=1,
        llm_stage_id=2,
        trace_id="abc",
    )
    run_async(repo.add(task))
    assert session.added[0] is task

    session.result = task
    found = run_async(repo.get_by_trace_id("abc"))
    assert found is task
    assert "spellcheck_tasks" in str(session.last_stmt)


def test_search_request_repository_add_many() -> None:
    session = RecordingSession()
    repo = SearchRequestRepository(session)
    requests = [
        SearchRequest(
            task_id=1,
            stage_id=2,
            template="<query>",
            rendered_query="hello",
        ),
        SearchRequest(
            task_id=1,
            stage_id=2,
            template="alt",
            rendered_query="world",
        ),
    ]
    run_async(repo.add_many(requests))
    assert session.flushed == 1
    assert all(item in session.added for item in requests)
