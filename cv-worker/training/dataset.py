from __future__ import annotations

import json
from pathlib import Path
from typing import Any

import numpy as np
import torch
from PIL import Image
from torch.utils.data import Dataset


class CocoDetectionDataset(Dataset):
    def __init__(self, root: str | Path, annotation_file: str | Path, train: bool = False) -> None:
        self.root = Path(root)
        payload = json.loads(Path(annotation_file).read_text(encoding="utf-8"))
        self.images = {item["id"]: item for item in payload["images"]}
        self.image_ids = sorted(self.images)
        self.annotations: dict[int, list[dict[str, Any]]] = {image_id: [] for image_id in self.image_ids}
        for annotation in payload.get("annotations", []):
            self.annotations.setdefault(annotation["image_id"], []).append(annotation)
        self.train = train

    def __len__(self) -> int:
        return len(self.image_ids)

    def __getitem__(self, index: int) -> tuple[torch.Tensor, dict[str, torch.Tensor]]:
        image_id = self.image_ids[index]
        info = self.images[image_id]
        image = Image.open(self.root / info["file_name"]).convert("RGB")
        image_array = np.asarray(image, dtype=np.float32) / 255.0
        tensor = torch.from_numpy(image_array.transpose(2, 0, 1)).contiguous()

        boxes: list[list[float]] = []
        labels: list[int] = []
        areas: list[float] = []
        for annotation in self.annotations[image_id]:
            x, y, width, height = annotation["bbox"]
            if width <= 0 or height <= 0:
                continue
            boxes.append([x, y, x + width, y + height])
            labels.append(int(annotation["category_id"]))
            areas.append(float(width * height))

        target = {
            "boxes": torch.tensor(boxes, dtype=torch.float32).reshape(-1, 4),
            "labels": torch.tensor(labels, dtype=torch.int64),
            "image_id": torch.tensor([image_id], dtype=torch.int64),
            "area": torch.tensor(areas, dtype=torch.float32),
            "iscrowd": torch.zeros(len(boxes), dtype=torch.int64),
        }
        if self.train and torch.rand(()) < 0.5:
            tensor = tensor.flip(-1)
            width = tensor.shape[-1]
            if len(boxes):
                flipped = target["boxes"].clone()
                flipped[:, 0] = width - target["boxes"][:, 2]
                flipped[:, 2] = width - target["boxes"][:, 0]
                target["boxes"] = flipped
        return tensor, target


def collate_fn(batch: list[tuple[torch.Tensor, dict[str, torch.Tensor]]]):
    return tuple(zip(*batch))

