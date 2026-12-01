from __future__ import annotations

import asyncio
import json
import os
import tempfile
import uuid
from datetime import datetime, timezone
from pathlib import Path

import nats
from minio import Minio

from . import MODEL_NAME, MODEL_VERSION
from .infer import run


async def main() -> None:
    nats_url = os.getenv("NATS_URL", "nats://localhost:4222")
    subject = os.getenv("CV_INPUT_SUBJECT", "inspection.photo_uploaded.v1")
    result_subject = os.getenv("CV_OUTPUT_SUBJECT", "inspection.analysis_completed.v1")
    client = Minio(os.getenv("MINIO_ENDPOINT", "localhost:9000"), access_key=os.getenv("MINIO_ACCESS_KEY", "minioadmin"), secret_key=os.getenv("MINIO_SECRET_KEY", "minioadminpassword"), secure=os.getenv("MINIO_USE_SSL", "false").lower() == "true")
    nc = await nats.connect(nats_url)
    checkpoint = Path(os.getenv("MODEL_PATH", "/app/models/surface-defect-detector.pt"))
    bucket = os.getenv("MINIO_BUCKET", "quality-inspections")
    if not client.bucket_exists(bucket):
        client.make_bucket(bucket)

    async def handler(message):
        input_event = json.loads(message.data)
        payload = input_event.get("payload", input_event)
        object_key = payload["object_key"]
        with tempfile.TemporaryDirectory() as temporary:
            source = Path(temporary) / "source.png"
            annotated = Path(temporary) / "annotated.png"
            result_file = Path(temporary) / "result.json"
            client.fget_object(bucket, object_key, str(source))
            run(source, checkpoint, result_file, annotated, float(os.getenv("MODEL_THRESHOLD", "0.5")), None)
            annotated_key = f"{object_key}.annotated.{MODEL_VERSION}.png"
            client.fput_object(bucket, annotated_key, str(annotated), content_type="image/png")
            result = json.loads(result_file.read_text(encoding="utf-8"))
            result.update({"inspection_id": payload["inspection_id"], "image_id": payload["image_id"], "model_name": MODEL_NAME, "model_version": MODEL_VERSION, "annotated_object_key": annotated_key})
            event = {
                "event_id": str(uuid.uuid5(uuid.NAMESPACE_URL, f"{payload['image_id']}:{MODEL_VERSION}")),
                "event_type": result_subject,
                "aggregate_id": payload["inspection_id"],
                "correlation_id": input_event.get("correlation_id") or str(uuid.uuid4()),
                "occurred_at": datetime.now(timezone.utc).isoformat(),
                "payload": result,
            }
            await nc.publish(result_subject, json.dumps(event).encode("utf-8"))
            await nc.flush()

    await nc.subscribe(subject, cb=handler)
    await asyncio.Event().wait()


if __name__ == "__main__":
    asyncio.run(main())

