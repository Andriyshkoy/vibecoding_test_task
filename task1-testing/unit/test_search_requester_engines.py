from __future__ import annotations

from datetime import datetime
from unittest.mock import AsyncMock, patch

import pytest

from search_requester.engines.base import SearchEngineError
from search_requester.engines.yandex import YandexSearchRequester
from search_requester.models import RequestData, StageData
from search_requester.yandex_client import YandexSearchError
from api.app.models.enums import SearchEngine, SearchRequestStatus

from task_1_testing_utils import run_async


def _stage(credentials):
    return StageData(id=1, slug="stage", engine=SearchEngine.YANDEX, credentials=credentials)


def _request():
    return RequestData(id=2, task_id=3, rendered_query="query", status=SearchRequestStatus.CREATED)


def test_yandex_requester_requires_api_key() -> None:
    requester = YandexSearchRequester()
    with pytest.raises(SearchEngineError) as exc:
        run_async(requester.submit(_stage({}), _request()))
    assert "missing_api_key" in exc.value.reason


def test_yandex_requester_submits_successfully() -> None:
    requester = YandexSearchRequester()
    fake_response = ("req-id", datetime.utcnow())
    with patch.object(requester, "_client", autospec=True) as client:
        client.submit = AsyncMock(return_value=fake_response)
        result = run_async(requester.submit(_stage({"api_key": "key"}), _request()))
    assert result.external_request_id == "req-id"


def test_yandex_requester_wraps_client_errors() -> None:
    requester = YandexSearchRequester()
    with patch.object(requester, "_client", autospec=True) as client:
        client.submit = AsyncMock(side_effect=YandexSearchError("oops"))
        with pytest.raises(SearchEngineError) as exc:
            run_async(requester.submit(_stage({"api_key": "key"}), _request()))
    assert exc.value.reason == "oops"
