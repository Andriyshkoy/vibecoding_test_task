from __future__ import annotations

import base64
from unittest.mock import AsyncMock, patch

import pytest

from api.app.models.enums import SearchEngine, SearchRequestStatus
from search_responder.engines.base import SearchEngineResponseError
from search_responder.engines.yandex import YandexSearchResponder
from search_responder.models import PendingRequest, StageData

from task_1_testing_utils import run_async

_yandex_module = __import__("search_responder.engines.yandex", fromlist=["settings"])


def _stage(credentials):
    return StageData(id=1, slug="stage", engine=SearchEngine.YANDEX, credentials=credentials)


def _request(external_id: str | None = "req") -> PendingRequest:
    return PendingRequest(
        id=2,
        task_id=3,
        status=SearchRequestStatus.WAITING,
        external_request_id=external_id or "",
    )


@pytest.fixture
def responder() -> YandexSearchResponder:
    with patch(
        "search_responder.engines.yandex.YandexOperationClient",
        autospec=True,
    ) as factory, patch(
        "search_responder.engines.yandex.asyncio.sleep",
        new=AsyncMock(),
    ):
        client_instance = AsyncMock()
        factory.return_value = client_instance
        original = (
            _yandex_module.settings.poll_initial_delay_seconds,
            _yandex_module.settings.poll_max_attempts,
            _yandex_module.settings.poll_interval_seconds,
        )
        _yandex_module.settings.poll_initial_delay_seconds = 0
        _yandex_module.settings.poll_max_attempts = 2
        _yandex_module.settings.poll_interval_seconds = 0
        instance = YandexSearchResponder()
        instance._client = client_instance
        try:
            yield instance
        finally:
            (
                _yandex_module.settings.poll_initial_delay_seconds,
                _yandex_module.settings.poll_max_attempts,
                _yandex_module.settings.poll_interval_seconds,
            ) = original


def test_responder_requires_api_key(responder: YandexSearchResponder) -> None:
    with pytest.raises(SearchEngineResponseError) as exc:
        run_async(responder.fetch(_stage({}), _request()))
    assert exc.value.reason == "missing_api_key"


def test_responder_requires_external_id(responder: YandexSearchResponder) -> None:
    with pytest.raises(SearchEngineResponseError) as exc:
        run_async(responder.fetch(_stage({"api_key": "k"}), _request(external_id=None)))
    assert exc.value.reason == "missing_external_request_id"


def test_responder_success(responder: YandexSearchResponder) -> None:
    payload = {
        "done": True,
        "response": {"rawData": base64.b64encode(b"<xml/>").decode("ascii")},
    }
    responder._client.get_operation = AsyncMock(return_value=payload)
    result = run_async(responder.fetch(_stage({"api_key": "k"}), _request()))
    assert result.raw_xml == "<xml/>"
    assert result.metadata["operation"] == payload


def test_responder_handles_remote_error(responder: YandexSearchResponder) -> None:
    payload = {"done": True, "error": {"code": 13}}
    responder._client.get_operation = AsyncMock(return_value=payload)
    with pytest.raises(SearchEngineResponseError) as exc:
        run_async(responder.fetch(_stage({"api_key": "k"}), _request()))
    assert exc.value.reason == "remote_error"


def test_responder_times_out(responder: YandexSearchResponder) -> None:
    payload = {"done": False}
    responder._client.get_operation = AsyncMock(return_value=payload)
    _yandex_module.settings.poll_max_attempts = 1
    with pytest.raises(SearchEngineResponseError) as exc:
        run_async(responder.fetch(_stage({"api_key": "k"}), _request()))
    assert exc.value.reason == "timeout"


def test_responder_rejects_invalid_raw_data(responder: YandexSearchResponder) -> None:
    payload = {
        "done": True,
        "response": {"rawData": "not-base64%%"},
    }
    responder._client.get_operation = AsyncMock(return_value=payload)
    with pytest.raises(SearchEngineResponseError) as exc:
        run_async(responder.fetch(_stage({"api_key": "k"}), _request()))
    assert exc.value.reason == "invalid_raw_data"
