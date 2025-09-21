from __future__ import annotations

from unittest.mock import AsyncMock, patch

from api.app.messaging.task_producer import TaskProducer

from task_1_testing_utils import run_async


def test_task_producer_lifecycle_and_send() -> None:
    with patch("api.app.messaging.task_producer.AIOKafkaProducer", autospec=True) as factory:
        backend = AsyncMock()
        factory.return_value = backend
        producer = TaskProducer(
            bootstrap_servers="localhost:9092",
            topic="spellcheck.tasks",
            client_id="test-client",
        )

        run_async(producer.start())
        assert backend.start.await_count == 1

        payload = {"foo": "bar"}
        run_async(producer.send_task_created(payload))
        backend.send_and_wait.assert_awaited_once()
        args, kwargs = backend.send_and_wait.await_args
        assert args[0] == "spellcheck.tasks"
        assert args[1] == payload
        assert kwargs == {}

        run_async(producer.stop())
        backend.stop.assert_awaited_once()
