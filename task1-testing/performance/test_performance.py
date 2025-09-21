from __future__ import annotations

from time import perf_counter

from search_normalizer.parsers.yandex import YandexSearchResponseParser


def test_yandex_parser_handles_large_payload_quickly() -> None:
    docs = []
    for index in range(100):
        docs.append(
            f"<group><doc type='web'><url>https://example.com/{index}</url><domain>example.com</domain><title>Doc {index}</title></doc></group>"
        )
    payload = (
        "<yandexsearch><request><query>q</query></request><response>"
        "<results><grouping attr='d' mode='flat'>"
        + "".join(docs)
        + "</grouping></results></response></yandexsearch>"
    )
    parser = YandexSearchResponseParser()
    start = perf_counter()
    parsed = parser.parse(payload)
    duration = perf_counter() - start
    assert len(parsed.documents) == 100
    assert duration < 0.5, f"Parser took too long: {duration:.3f}s"
