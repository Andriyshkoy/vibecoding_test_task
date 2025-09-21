from __future__ import annotations

import asyncio

import pytest

from api.app.db.uow import UnitOfWork


class Session:
    def __init__(self) -> None:
        self.commits = 0
        self.rollbacks = 0
        self.closed = 0

    async def commit(self) -> None:
        self.commits += 1

    async def rollback(self) -> None:
        self.rollbacks += 1

    async def close(self) -> None:
        self.closed += 1


async def _raise_error(uow: UnitOfWork) -> None:
    raise ValueError("boom")


def test_unit_of_work_commits_on_success() -> None:
    session = Session()
    uow = UnitOfWork(session_factory=lambda: session)  # type: ignore[arg-type]

    async def _run() -> None:
        async with uow as ctx:
            assert ctx.session is session

    asyncio.run(_run())
    assert session.commits == 1
    assert session.rollbacks == 0
    assert session.closed == 1


def test_unit_of_work_rolls_back_on_error() -> None:
    session = Session()
    uow = UnitOfWork(session_factory=lambda: session)  # type: ignore[arg-type]

    async def _run() -> None:
        async with uow:
            raise ValueError("boom")

    import asyncio

    with pytest.raises(ValueError):
        asyncio.run(_run())

    assert session.commits == 0
    assert session.rollbacks == 1
    assert session.closed == 1


def test_unit_of_work_explicit_commit_and_rollback_require_session() -> None:
    uow = UnitOfWork()
    with pytest.raises(RuntimeError):
        asyncio.run(uow.commit())
    with pytest.raises(RuntimeError):
        asyncio.run(uow.rollback())
