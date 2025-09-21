from __future__ import annotations

from datetime import UTC, datetime
from types import SimpleNamespace
from unittest.mock import AsyncMock, patch

import pytest

from api.app.models.enums import LLMMode, SearchEngine, SearchRequestStatus, TaskStatus
from search_normalizer.processor import SearchNormalizationProcessor
from search_requester.engines.base import SearchEngineError, SubmitResult
from search_requester.models import RequestData, StageData
from search_requester.processor import SearchRequester
from search_responder.models import PendingRequest
from search_responder.processor import SearchResponsePoller

from task_1_testing_utils import DummyAsyncSession, DummyUnitOfWork, build_uow_factory, run_async


def _dummy_uow() -> DummyUnitOfWork:
    return DummyUnitOfWork(DummyAsyncSession())


@pytest.fixture(autouse=True)
def reset_settings():
    norm_module = __import__("search_normalizer.processor", fromlist=["settings"])
    req_module = __import__("search_requester.processor", fromlist=["settings"])
    resp_module = __import__("search_responder.processor", fromlist=["settings"])
    norm_module.settings.kafka_prompt_topic = "prompt-topic"
    req_module.settings.kafka_search_request_topic = "requests-topic"
    req_module.settings.kafka_task_topic = "task-topic"
    resp_module.settings.kafka_search_response_topic = "responses-topic"
    resp_module.settings.kafka_search_request_topic = "requests-topic"
    yield


def test_normalization_processor_processes_event_success(monkeypatch=None) -> None:
    producer = AsyncMock()
    consumer = AsyncMock()
    processor = SearchNormalizationProcessor(consumer, producer, _dummy_uow)
    processor._parsers = {SearchEngine.YANDEX: SimpleNamespace(parse=lambda payload: SimpleNamespace(documents=[], suggestions=SimpleNamespace(reask=None, reask_original=None), found_entries=[], misspell_rules=[], related_items=[]))}

    search_request = SimpleNamespace(
        id=1,
        status=SearchRequestStatus.RECEIVED,
        task=SimpleNamespace(
            id=7,
            trace_id="trace",
            status=TaskStatus.SEARCHING,
            llm_stage=SimpleNamespace(slug="llm", mode=LLMMode.SINGLE),
            llm_stage_id=9,
            search_requests=[],
        ),
    )
    processor._load_search_request = AsyncMock(return_value=search_request)
    processor._find_existing_parsed = AsyncMock(return_value=None)
    processor._maybe_create_prompt = AsyncMock(return_value={"prompt": "data"})

    parsed_response = SimpleNamespace(id=5, search_request=search_request)

    with patch("search_normalizer.processor.SearchResponsePersister", autospec=True) as persister_cls:
        persister = AsyncMock()
        persister.persist.return_value = parsed_response
        persister_cls.return_value = persister
        event = {
            "engine": "yandex",
            "search_request_id": 1,
            "task_id": 7,
            "raw_xml": "<xml/>",
            "metadata": {"k": "v"},
        }
        run_async(processor._process_event(event))

    processor._maybe_create_prompt.assert_awaited()
    producer.send_and_wait.assert_awaited_once()
    args, _kwargs = producer.send_and_wait.await_args
    assert args[0] == "prompt-topic"


def test_normalization_processor_missing_fields_skips() -> None:
    producer = AsyncMock()
    consumer = AsyncMock()
    processor = SearchNormalizationProcessor(consumer, producer, _dummy_uow)
    run_async(processor._process_event({"engine": "yandex"}))
    producer.send_and_wait.assert_not_called()


def test_normalization_processor_parse_failure_marks_failed() -> None:
    producer = AsyncMock()
    consumer = AsyncMock()
    processor = SearchNormalizationProcessor(consumer, producer, _dummy_uow)

    class FailingParser:
        def parse(self, _payload):
            raise ValueError("bad payload")

    processor._parsers = {SearchEngine.YANDEX: FailingParser()}
    task = SimpleNamespace(status=TaskStatus.SEARCHING)
    search_request = SimpleNamespace(
        id=1,
        status=SearchRequestStatus.RECEIVED,
        task=task,
    )
    processor._load_search_request = AsyncMock(return_value=search_request)
    processor._find_existing_parsed = AsyncMock(return_value=None)

    with patch("search_normalizer.processor.SearchResponsePersister", autospec=True):
        run_async(
            processor._process_event(
                {
                    "engine": "yandex",
                    "search_request_id": 1,
                    "task_id": 7,
                    "raw_xml": "<xml/>",
                }
            )
        )

    assert search_request.status == SearchRequestStatus.FAILED
    assert task.status == TaskStatus.FAILED
    producer.send_and_wait.assert_not_called()


def test_search_requester_process_event_success() -> None:
    producer = AsyncMock()
    consumer = AsyncMock()
    requester = SearchRequester(consumer, producer)

    class SuccessfulHandler:
        def __init__(self) -> None:
            self.calls: list[tuple[StageData, RequestData]] = []

        async def submit(self, stage: StageData, request: RequestData) -> SubmitResult:
            self.calls.append((stage, request))
            return SubmitResult("ext", datetime.now(UTC))

        async def close(self) -> None:  # pragma: no cover - not invoked here
            return None

    handler = SuccessfulHandler()
    requester._handlers = {SearchEngine.YANDEX: handler}
    stage = StageData(id=1, slug="stage", engine=SearchEngine.YANDEX, credentials={})
    requests = [
        RequestData(id=2, task_id=3, rendered_query="q", status=SearchRequestStatus.CREATED)
    ]
    requester._load_stage_and_requests = AsyncMock(return_value=(stage, requests))
    requester._persist_results = AsyncMock()
    requester._fail_task = AsyncMock()

    run_async(
        requester._process_event(
            {
                "trace_id": "trace",
                "task_id": 3,
                "search_stage": "stage",
                "search_request_ids": [2],
                "engine": "yandex",
            }
        )
    )

    assert len(handler.calls) == 1
    producer.send_and_wait.assert_awaited_once()
    requester._fail_task.assert_not_called()


def test_search_requester_missing_stage_calls_fail_task() -> None:
    requester = SearchRequester(AsyncMock(), AsyncMock())
    requester._handlers = {SearchEngine.YANDEX: AsyncMock()}
    requester._load_stage_and_requests = AsyncMock(return_value=(None, []))
    requester._persist_results = AsyncMock()
    requester._fail_task = AsyncMock()

    run_async(
        requester._process_event(
            {
                "task_id": 1,
                "search_stage": "missing",
                "search_request_ids": [],
                "engine": "yandex",
            }
        )
    )

    requester._fail_task.assert_awaited()
    requester._handlers[SearchEngine.YANDEX].submit.assert_not_called()


def test_search_requester_handler_failure_marks_task() -> None:
    requester = SearchRequester(AsyncMock(), AsyncMock())
    class FailingHandler:
        async def submit(self, stage: StageData, request: RequestData) -> SubmitResult:
            raise SearchEngineError("boom")

        async def close(self) -> None:  # pragma: no cover - not invoked here
            return None

    requester._handlers = {SearchEngine.YANDEX: FailingHandler()}
    stage = StageData(id=1, slug="stage", engine=SearchEngine.YANDEX, credentials={})
    request = RequestData(id=2, task_id=3, rendered_query="q", status=SearchRequestStatus.CREATED)
    requester._load_stage_and_requests = AsyncMock(return_value=(stage, [request]))
    requester._persist_results = AsyncMock()
    requester._fail_task = AsyncMock()

    run_async(
        requester._process_event(
            {
                "task_id": 3,
                "search_stage": "stage",
                "search_request_ids": [2],
                "engine": "yandex",
            }
        )
    )

    requester._fail_task.assert_awaited()
    requester._persist_results.assert_awaited()


def test_search_responder_process_event_success() -> None:
    poller = SearchResponsePoller(AsyncMock(), AsyncMock())
    handler = AsyncMock()
    handler.fetch.return_value = SimpleNamespace(
        raw_xml="<xml/>",
        received_at=datetime.now(UTC),
        metadata={"m": 1},
    )
    poller._handlers = {SearchEngine.YANDEX: handler}
    stage = StageData(id=1, slug="stage", engine=SearchEngine.YANDEX, credentials={})
    pending = PendingRequest(id=2, task_id=3, status=SearchRequestStatus.WAITING, external_request_id="ext")
    poller._load_stage_and_request = AsyncMock(return_value=(stage, pending))
    poller._persist_success = AsyncMock()
    poller._mark_failure = AsyncMock()

    run_async(
        poller._process_event(
            {
                "task_id": 3,
                "trace_id": "trace",
                "search_stage": "stage",
                "search_request_id": 2,
                "engine": "yandex",
                "external_request_id": "ext",
            }
        )
    )

    handler.fetch.assert_awaited_once()
    poller._persist_success.assert_awaited_once()
    poller._producer.send_and_wait.assert_awaited_once()


def test_search_responder_missing_request_marks_failure() -> None:
    poller = SearchResponsePoller(AsyncMock(), AsyncMock())
    poller._handlers = {SearchEngine.YANDEX: AsyncMock()}
    poller._load_stage_and_request = AsyncMock(return_value=(None, None))
    poller._mark_failure = AsyncMock()

    run_async(
        poller._process_event(
            {
                "task_id": 3,
                "search_stage": "missing",
                "search_request_id": 2,
                "engine": "yandex",
                "external_request_id": "ext",
            }
        )
    )

    poller._mark_failure.assert_awaited()
    poller._producer.send_and_wait.assert_not_called()
