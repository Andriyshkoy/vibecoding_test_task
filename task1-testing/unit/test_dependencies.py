from __future__ import annotations

from types import SimpleNamespace

from api.app.dependencies import (
    get_llm_stage_service,
    get_search_stage_service,
    get_task_producer,
    get_task_service,
    get_uow_factory,
)
from api.app.messaging.task_producer import TaskProducer
from api.app.services.stages import LLMStageService, SearchStageService
from api.app.services.tasks import SpellcheckTaskService


class DummyProducer:
    async def start(self) -> None:  # pragma: no cover - not used here
        return None

    async def stop(self) -> None:  # pragma: no cover - not used here
        return None


class DummyRequest:
    def __init__(self, producer: TaskProducer | None) -> None:
        state = SimpleNamespace(task_producer=producer)
        self.app = SimpleNamespace(state=state)


def test_get_uow_factory_returns_unit_of_work_class() -> None:
    factory = get_uow_factory()
    assert callable(factory)
    instance = factory()
    assert hasattr(instance, "__aenter__")
    assert instance.session is None


def test_get_search_stage_service_provides_service() -> None:
    service = get_search_stage_service(get_uow_factory())
    assert isinstance(service, SearchStageService)


def test_get_llm_stage_service_provides_service() -> None:
    service = get_llm_stage_service(get_uow_factory())
    assert isinstance(service, LLMStageService)


def test_get_task_service_requires_producer() -> None:
    producer = DummyProducer()
    service = get_task_service(get_uow_factory(), producer)  # type: ignore[arg-type]
    assert isinstance(service, SpellcheckTaskService)


def test_get_task_producer_returns_instance() -> None:
    producer = DummyProducer()
    request = DummyRequest(producer)
    assert get_task_producer(request) is producer


def test_get_task_producer_raises_when_missing() -> None:
    request = DummyRequest(None)  # type: ignore[arg-type]
    try:
        get_task_producer(request)
    except RuntimeError as exc:
        assert "Task producer" in str(exc)
    else:  # pragma: no cover - guard
        raise AssertionError("RuntimeError not raised")
