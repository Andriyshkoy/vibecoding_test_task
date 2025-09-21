from __future__ import annotations

import base64

from search_normalizer.processor import _decode_payload, _hash_payload, _parse_datetime


def test_decode_payload_handles_base64_and_plain_text() -> None:
    raw = "<xml>data</xml>"
    encoded = base64.b64encode(raw.encode("utf-8")).decode("ascii")
    assert _decode_payload(encoded) == raw
    assert _decode_payload(raw) == raw
    assert _decode_payload("not-base64%%") == "not-base64%%"


def test_parse_datetime_accepts_isoformat() -> None:
    assert _parse_datetime("2024-05-01T12:00:00Z").hour == 12
    assert _parse_datetime("2024-05-01T12:00:00+03:00").hour == 9
    assert _parse_datetime("invalid") is None


def test_hash_payload_is_deterministic() -> None:
    payload = {"a": 1, "b": 2}
    first = _hash_payload(payload)
    second = _hash_payload(payload)
    assert first == second
    assert len(first) == 64
