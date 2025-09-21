from __future__ import annotations

import pytest

from search_normalizer.parsers.yandex import YandexSearchResponseParser


def test_yandex_parser_extracts_core_fields() -> None:
    payload = """
    <yandexsearch>
      <request>
        <query>hello</query>
        <rewritten-query>hello world</rewritten-query>
        <page>1</page>
        <maxpassages>2</maxpassages>
      </request>
      <response reqid="req-1" retries="2" clid="clid" full-time-ms="12.3">
        <found priority="all">3</found>
        <found priority="strict">1</found>
        <found-human>about 3 results</found-human>
        <misspell should-apply="1">
          <text>helo</text>
          <source-text>hello</source-text>
          <rule>typo</rule>
        </misspell>
        <results>
          <grouping attr="d" mode="flat" docs-in-group="1">
            <group>
              <doc type="web">
                <url>https://example.com</url>
                <domain>example.com</domain>
                <title><hlword>Hello</hlword> world</title>
                <snippet>Snippet</snippet>
                <passages>
                  <passage>First passage</passage>
                </passages>
                <sitelinks>
                  <link>
                    <title>More</title>
                    <url>https://example.com/more</url>
                  </link>
                </sitelinks>
              </doc>
            </group>
          </grouping>
        </results>
      </response>
    </yandexsearch>
    """
    parser = YandexSearchResponseParser()
    parsed = parser.parse(payload)

    assert parsed.reqid == "req-1"
    assert parsed.request_query == "hello"
    assert parsed.request_page == 1
    assert parsed.found_all == 3
    assert parsed.found_strict == 1
    assert parsed.suggestions.misspell == "helo"
    assert parsed.suggestions.misspell_original == "hello"
    assert parsed.documents[0].url == "https://example.com"
    assert parsed.documents[0].passages == ["First passage"]
    assert parsed.documents[0].sitelinks[0].url == "https://example.com/more"


def test_yandex_parser_rejects_invalid_root() -> None:
    parser = YandexSearchResponseParser()
    with pytest.raises(ValueError):
        parser.parse("<root></root>")


def test_yandex_parser_rejects_invalid_xml() -> None:
    parser = YandexSearchResponseParser()
    with pytest.raises(ValueError):
        parser.parse("<broken")
