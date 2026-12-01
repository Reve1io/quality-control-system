from __future__ import annotations

import argparse
import json
from pathlib import Path

import torch
from torch.utils.data import DataLoader
from torchmetrics.detection import MeanAveragePrecision

from src.model import load_checkpoint
from training.dataset import CocoDetectionDataset, collate_fn


def evaluate(args: argparse.Namespace) -> None:
    device = torch.device(args.device or ("cuda" if torch.cuda.is_available() else "cpu"))
    root = Path(args.dataset)
    split = args.split
    dataset = CocoDetectionDataset(root / split, root / f"instances_{split}.json")
    loader = DataLoader(dataset, batch_size=args.batch_size, shuffle=False, num_workers=args.workers, collate_fn=collate_fn)
    model, metadata = load_checkpoint(args.checkpoint, device)
    metric = MeanAveragePrecision(box_format="xyxy", iou_type="bbox", class_metrics=True)
    with torch.inference_mode():
        for images, targets in loader:
            predictions = model([image.to(device) for image in images])
            metric.update(
                [{key: value.detach().cpu() for key, value in prediction.items()} for prediction in predictions],
                [{"boxes": target["boxes"].cpu(), "labels": target["labels"].cpu()} for target in targets],
            )
    result = {key: value.tolist() if hasattr(value, "tolist") else value for key, value in metric.compute().items()}
    result.update({"checkpoint": str(args.checkpoint), "split": split, "images": len(dataset), "model_name": metadata.get("model_name"), "model_version": metadata.get("model_version")})
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, indent=2), encoding="utf-8")
    print(json.dumps(result, indent=2))


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--dataset", type=Path, default=Path("datasets/processed/synosis"))
    parser.add_argument("--checkpoint", type=Path, required=True)
    parser.add_argument("--split", choices=("train", "validation", "test"), default="test")
    parser.add_argument("--output", type=Path, default=Path("artifacts/metrics.json"))
    parser.add_argument("--batch-size", type=int, default=2)
    parser.add_argument("--workers", type=int, default=0)
    parser.add_argument("--device")
    evaluate(parser.parse_args())


if __name__ == "__main__":
    main()

