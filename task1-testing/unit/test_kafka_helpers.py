from __future__ import annotations

import asyncio
from unittest.mock import AsyncMock, patch

import pytest

MODULES = [
    "search_normalizer.kafka",
    "search_requester.kafka",
    "search_responder.kafka",
]


@pytest.mark.parametrize("module_name", MODULES)
def test_kafka_serialization_roundtrip(module_name: str) -> None:
    module = __import__(module_name, fromlist=["_serialize", "_deserialize"])
    payload = {"a": 1, "b": "text"}
    blob = module._serialize(payload)
    assert isinstance(blob, bytes)
    decoded = module._deserialize(blob)
    assert decoded == payload


@pytest.mark.parametrize("module_name", MODULES)
def test_kafka_builders_use_aiokafka(module_name: str) -> None:
    module = __import__(module_name, fromlist=["build_consumer", "build_producer", "stop_kafka"])
    module.settings.kafka_bootstrap_servers = "kafka:9092"
    module.settings.kafka_client_id = "client"
    module.settings.kafka_group_id = "group"

    if module_name.endswith("search_normalizer.kafka"):
        module.settings.kafka_search_response_topic = "response-topic"
        module.settings.kafka_prompt_topic = "prompt-topic"
    elif module_name.endswith("search_requester.kafka"):
        module.settings.kafka_task_topic = "task-topic"
        module.settings.kafka_search_request_topic = "request-topic"
    else:
        module.settings.kafka_search_request_topic = "request-topic"
        module.settings.kafka_search_response_topic = "response-topic"

    with patch(f"{module_name}.AIOKafkaConsumer", autospec=True) as consumer_cls, patch(
        f"{module_name}.AIOKafkaProducer", autospec=True
    ) as producer_cls:
        consumer = module.build_consumer()
        producer = module.build_producer()
        assert consumer_cls.called
        assert producer_cls.called

        consumer_instance = AsyncMock()
        producer_instance = AsyncMock()
        asyncio.run(module.stop_kafka(consumer_instance, producer_instance))
        assert consumer_instance.stop.await_count == 1
        assert producer_instance.stop.await_count == 1
