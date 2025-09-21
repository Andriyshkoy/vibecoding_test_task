from __future__ import annotations

from datetime import datetime

from api.app.models import SearchRequest
from api.app.models.enums import SearchRequestStatus
from search_normalizer.parsers.base import (
    ParsedDocument,
    ParsedFoundEntry,
    ParsedMisspellRule,
    ParsedRelatedItem,
    ParsedSearchResponse,
    ParsedSitelink,
)
from search_normalizer.persistence import (
    SearchResponsePersister,
    _ensure_mapping,
    _extract_http_status,
)

from task_1_testing_utils import DummyAsyncSession, run_async


def _build_parsed() -> ParsedSearchResponse:
    parsed = ParsedSearchResponse()
    parsed.found_entries.append(ParsedFoundEntry(priority="all", count=3))
    parsed.found_entries.append(ParsedFoundEntry(priority="other", count=1))
    parsed.misspell_rules.append(
        ParsedMisspellRule(
            rule_name="typo",
            original="helo",
            replacement="hello",
            position=1,
            confidence=0.9,
        )
    )
    parsed.related_items.append(
        ParsedRelatedItem(
            kind="related",
            title="Link",
            text="Text",
            url="https://example.com",
            position=1,
        )
    )
    document = ParsedDocument(
        rank=1,
        group_attr="d",
        group_mode="flat",
        group_index=0,
        docs_in_group=1,
        doc_position=1,
        kind="web",
        url="https://example.com",
        domain="example.com",
        title="Example",
        headline="Headline",
        snippet="Snippet",
        passages=["passage"],
        properties={"lang": "en", "score": 0.8},
        sitelinks=[
            ParsedSitelink(
                position=1,
                title="Go",
                url="https://example.com/go",
                snippet=""
            )
        ],
    )
    parsed.documents.append(document)
    return parsed


def test_persister_adds_rows_and_updates_status() -> None:
    session = DummyAsyncSession()
    persister = SearchResponsePersister(session)
    search_request = SearchRequest(
        task_id=1,
        stage_id=2,
        template="<query>",
        rendered_query="hello",
    )
    search_request.id = 99
    search_request.status = SearchRequestStatus.RECEIVED

    parsed = _build_parsed()

    run_async(
        persister.persist(
            search_request=search_request,
            external_request_id="ext",
            raw_payload="<xml />",
            metadata={"http_status": "201"},
            received_at=datetime.utcnow(),
            parsed=parsed,
        )
    )

    # Expect raw + parsed rows + found + misspell + related + result + passage + property + sitelinks
    added_types = {obj.__class__.__name__ for obj in session.added}
    assert "SearchRawResponse" in added_types
    assert "SearchParsedResponse" in added_types
    assert "SearchResponseFound" in added_types
    assert "SearchResponseMisspellRule" in added_types
    assert "SearchResponseRelatedItem" in added_types
    assert "SearchResult" in added_types
    assert "SearchResultPassage" in added_types
    assert "SearchResultProperty" in added_types
    assert "SearchResultSitelink" in added_types
    assert search_request.status == SearchRequestStatus.PARSED


def test_helper_functions_handle_edge_cases() -> None:
    assert _ensure_mapping(None) == {}
    assert _ensure_mapping({"a": 1}) == {"a": 1}
    assert _extract_http_status({"http_status": 418}) == 418
    assert _extract_http_status({"http_status": "nope"}) == 200
    assert _extract_http_status(None) == 200
