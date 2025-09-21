from __future__ import annotations

from datetime import datetime
from unittest.mock import AsyncMock, patch

import httpx
import pytest

from search_requester.yandex_client import YandexSearchClient, YandexSearchError
from task_1_testing_utils import run_async


class DummyResponse:
    def __init__(self, status_code: int, payload: dict, text: str = "") -> None:
        self.status_code = status_code
        self._payload = payload
        self.text = text

    def json(self) -> dict:
        return self._payload


@pytest.fixture
def client() -> YandexSearchClient:
    with patch("search_requester.yandex_client.httpx.AsyncClient", autospec=True) as factory:
        instance = AsyncMock()
        factory.return_value = instance
        yield YandexSearchClient()


def test_submit_returns_request_id(client: YandexSearchClient) -> None:
    client._client.post = AsyncMock(return_value=DummyResponse(200, {"id": "abc"}))
    request_id, sent_at = run_async(client.submit("key", {"a": 1}))
    assert request_id == "abc"
    assert isinstance(sent_at, datetime)


def test_submit_raises_on_http_error(client: YandexSearchClient) -> None:
    client._client.post = AsyncMock(return_value=DummyResponse(500, {}, text="boom"))
    with pytest.raises(YandexSearchError) as exc:
        run_async(client.submit("key", {"a": 1}))
    assert "http_500" in exc.value.reason


def test_submit_handles_missing_request_id(client: YandexSearchClient) -> None:
    client._client.post = AsyncMock(return_value=DummyResponse(200, {}))
    with pytest.raises(YandexSearchError) as exc:
        run_async(client.submit("key", {"a": 1}))
    assert exc.value.reason == "missing_request_id"


def test_submit_wraps_network_errors(client: YandexSearchClient) -> None:
    client._client.post = AsyncMock(side_effect=httpx.HTTPError("boom"))
    with pytest.raises(YandexSearchError) as exc:
        run_async(client.submit("key", {"a": 1}))
    assert exc.value.reason == "network_error"
