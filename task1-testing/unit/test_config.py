from __future__ import annotations

import os

from api.app.core.config import Settings, get_settings


def test_settings_use_cache() -> None:
    first = get_settings()
    second = get_settings()
    assert first is second


def test_settings_respects_env_override() -> None:
    get_settings.cache_clear()  # type: ignore[attr-defined]
    os.environ["DATABASE_URL"] = "postgresql+asyncpg://user:pass@host/db"
    try:
        settings = get_settings()
        assert isinstance(settings, Settings)
        assert settings.database_url == "postgresql+asyncpg://user:pass@host/db"
    finally:
        get_settings.cache_clear()  # type: ignore[attr-defined]
        os.environ.pop("DATABASE_URL", None)
