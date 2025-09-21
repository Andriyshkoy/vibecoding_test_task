from __future__ import annotations

from unittest.mock import AsyncMock, patch

import httpx
import pytest

from search_responder.yandex_client import YandexOperationClient, YandexOperationError

from task_1_testing_utils import run_async


class DummyResponse:
    def __init__(self, status_code: int, payload: dict, text: str = "") -> None:
        self.status_code = status_code
        self._payload = payload
        self.text = text

    def json(self) -> dict:
        return self._payload


@pytest.fixture
def client() -> YandexOperationClient:
    with patch("search_responder.yandex_client.httpx.AsyncClient", autospec=True) as factory:
        instance = AsyncMock()
        factory.return_value = instance
        yield YandexOperationClient()


def test_get_operation_success(client: YandexOperationClient) -> None:
    payload = {"done": True}
    client._client.get = AsyncMock(return_value=DummyResponse(200, payload))
    result = run_async(client.get_operation("key", "op"))
    assert result == payload


def test_get_operation_http_error(client: YandexOperationClient) -> None:
    client._client.get = AsyncMock(return_value=DummyResponse(403, {}, text="denied"))
    with pytest.raises(YandexOperationError) as exc:
        run_async(client.get_operation("key", "op"))
    assert exc.value.reason == "unauthorized"


def test_get_operation_network_error(client: YandexOperationClient) -> None:
    client._client.get = AsyncMock(side_effect=httpx.HTTPError("boom"))
    with pytest.raises(YandexOperationError) as exc:
        run_async(client.get_operation("key", "op"))
    assert exc.value.reason == "network_error"
