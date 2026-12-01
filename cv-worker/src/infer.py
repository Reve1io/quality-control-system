from __future__ import annotations

import argparse
import json
from pathlib import Path

import torch
from PIL import Image, ImageDraw

from . import CLASS_NAMES, MODEL_NAME, MODEL_VERSION
from .model import load_checkpoint


def run(image_path: Path, checkpoint_path: Path, output_json: Path, annotated_path: Path, threshold: float, device_name: str | None) -> None:
    device = torch.device(device_name or ("cuda" if torch.cuda.is_available() else "cpu"))
    model, metadata = load_checkpoint(checkpoint_path, device)
    image = Image.open(image_path).convert("RGB")
    tensor = torch.from_numpy(__import__("numpy").asarray(image, dtype="float32").transpose(2, 0, 1) / 255.0)
    with torch.inference_mode():
        prediction = model([tensor.to(device)])[0]
    names = metadata.get("classes", CLASS_NAMES)
    detections = []
    draw = ImageDraw.Draw(image)
    for box, label, score in zip(prediction["boxes"].cpu().tolist(), prediction["labels"].cpu().tolist(), prediction["scores"].cpu().tolist()):
        if score < threshold or label >= len(names):
            continue
        x_min, y_min, x_max, y_max = box
        category = names[label]
        detections.append({"category": category, "score": score, "bbox": [x_min, y_min, x_max, y_max], "area_ratio": max(0.0, (x_max - x_min) * (y_max - y_min) / (image.width * image.height))})
        draw.rectangle(box, outline="red", width=max(2, image.width // 500))
        draw.text((x_min, max(0, y_min - 14)), f"{category} {score:.2f}", fill="red")
    annotated_path.parent.mkdir(parents=True, exist_ok=True)
    output_json.parent.mkdir(parents=True, exist_ok=True)
    image.save(annotated_path)
    output_json.write_text(json.dumps({"model_name": metadata.get("model_name", MODEL_NAME), "model_version": metadata.get("model_version", MODEL_VERSION), "has_visible_defect": bool(detections), "overall_score": max((item["score"] for item in detections), default=0.0), "detections": detections, "annotated_object_key": str(annotated_path)}, indent=2), encoding="utf-8")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("image", type=Path)
    parser.add_argument("--checkpoint", type=Path, default=Path("cv-worker/models/surface-defect-detector.pt"))
    parser.add_argument("--output-json", type=Path, default=Path("analysis.json"))
    parser.add_argument("--annotated", type=Path, default=Path("annotated.png"))
    parser.add_argument("--threshold", type=float, default=0.5)
    parser.add_argument("--device")
    args = parser.parse_args()
    run(args.image, args.checkpoint, args.output_json, args.annotated, args.threshold, args.device)


if __name__ == "__main__":
    main()

