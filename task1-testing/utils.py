from __future__ import annotations

import asyncio
from collections.abc import Awaitable, Callable
from typing import Any, Generic, TypeVar

T = TypeVar("T")


def run_async(awaitable: Awaitable[T]) -> T:
    """Run an awaitable in a fresh asyncio event loop."""
    return asyncio.run(awaitable)


class StubAsyncResult(Generic[T]):
    def __init__(self, value: T) -> None:
        self.value = value

    def scalar_one_or_none(self) -> T | None:
        return self.value

    def first(self) -> tuple[T] | None:
        if self.value is None:
            return None
        return (self.value,)

    def scalars(self) -> "StubScalarSequence[T]":
        if isinstance(self.value, list):
            return StubScalarSequence(self.value)
        if self.value is None:
            return StubScalarSequence([])
        return StubScalarSequence([self.value])


class StubScalarSequence(Generic[T]):
    def __init__(self, values: list[T]) -> None:
        self._values = values

    def all(self) -> list[T]:
        return list(self._values)


class DummyAsyncSession:
    """Minimal async session stub recording method usage."""

    def __init__(self) -> None:
        self.added: list[Any] = []
        self.flushed = 0
        self.executed: list[Any] = []
        self.commits = 0
        self.rollbacks = 0

    def add(self, obj: Any) -> None:
        if getattr(obj, "id", None) is None:
            setattr(obj, "id", len(self.added) + 1)
        self.added.append(obj)

    async def flush(self) -> None:
        self.flushed += 1

    async def execute(self, stmt: Any) -> StubAsyncResult[Any]:  # pragma: no cover - override in tests
        self.executed.append(stmt)
        return StubAsyncResult(None)

    async def get(self, model: Any, ident: Any) -> Any | None:  # pragma: no cover - override in tests
        return None

    async def commit(self) -> None:
        self.commits += 1

    async def rollback(self) -> None:
        self.rollbacks += 1

    async def close(self) -> None:
        return None


class DummyUnitOfWork:
    """Simple async context manager that exposes a stub session."""

    def __init__(self, session: DummyAsyncSession | None = None) -> None:
        self.session = session or DummyAsyncSession()
        self.entered = False
        self.exited = False
        self.exit_exc: tuple[type[BaseException] | None, BaseException | None] | None = None

    async def __aenter__(self) -> "DummyUnitOfWork":
        self.entered = True
        return self

    async def __aexit__(
        self,
        exc_type: type[BaseException] | None,
        exc: BaseException | None,
        _tb: Any,
    ) -> None:
        self.exited = True
        self.exit_exc = (exc_type, exc)

    async def commit(self) -> None:
        await self.session.commit()

    async def rollback(self) -> None:
        await self.session.rollback()


def build_uow_factory(uow: DummyUnitOfWork) -> Callable[[], DummyUnitOfWork]:
    """Return a factory callable compatible with service constructors."""

    def factory() -> DummyUnitOfWork:
        return uow

    return factory
