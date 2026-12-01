from __future__ import annotations

import argparse
import csv
import hashlib
import json
import re
from pathlib import Path
from typing import Iterable

from PIL import Image

CLASS_TO_ID = {"scratch": 1, "irr_scratch": 1, "complexscratch": 1, "flatscratch": 1, "dent": 2, "bigdent": 2, "smalldent": 2}
SYNTHETIC_CLASS_TO_ID = {1: 2, 2: 1, 3: 1, 4: 2}
SPLITS = ((0.0, 0.7, "train"), (0.7, 0.85, "validation"), (0.85, 1.0, "test"))


def canonical_class(value: str) -> int | None:
    normalized = value.strip().lower().replace(" ", "_")
    return CLASS_TO_ID.get(normalized)


def group_split(group_id: str) -> str:
    fraction = int(hashlib.sha256(group_id.encode("utf-8")).hexdigest()[:8], 16) / 0xFFFFFFFF
    for lower, upper, split in SPLITS:
        if lower <= fraction < upper:
            return split
    return "test"


def parse_bbox(path: Path) -> list[tuple[float, float, float, float, int]]:
    result = []
    for raw_line in path.read_text(encoding="utf-8").splitlines():
        line = raw_line.strip().strip("[]()")
        if not line or line.startswith("#"):
            continue
        parts = [part.strip(" []()\"'") for part in re.split(r"[,;\t ]+", line) if part.strip()]
        if len(parts) < 5:
            continue
        try:
            x_min, y_min, x_max, y_max = map(float, parts[:4])
        except ValueError:
            continue
        category = canonical_class(parts[4])
        if category is not None:
            result.append((x_min, y_min, x_max, y_max, category))
    return result


def image_dimensions(path: Path) -> tuple[int, int]:
    with Image.open(path) as image:
        return image.width, image.height


def iter_real(root: Path) -> Iterable[tuple[Path, str, list[tuple[float, float, float, float, int]]]]:
    for image_path in sorted(path for path in root.rglob("*.png") if "images" in path.parts):
        images_dir = next(parent for parent in image_path.parents if parent.name == "images")
        object_root = images_dir.parent
        object_id = object_root.name
        relative_image = image_path.relative_to(object_root / "images")
        bbox_path = object_root / "bboxes" / relative_image.with_suffix(".bbox")
        yield image_path, f"real:{object_id}", parse_bbox(bbox_path) if bbox_path.exists() else []


def discover_synthetic_mask(image_path: Path, root: Path) -> Path | None:
    labels_root = root / "common" / "labels" if (root / "common" / "labels").exists() else root / "labels"
    object_match = re.search(r"TB_(?:correct|defect)_(\d+)", image_path.as_posix())
    if object_match:
        orientation = "B" if int(object_match.group(1)) % 2 else "M"
    else:
        orientation = "M" if re.search(r"(?:^|[_/])M(?:[_/]|$)", image_path.as_posix()) else "B"
    instance_match = re.search(r"(\d+)$", image_path.parent.name)
    instance_dir = instance_match.group(1) if instance_match else image_path.parent.name
    candidates = list((labels_root / orientation / "segmentation_masks" / instance_dir).glob(f"{image_path.name}"))
    if candidates:
        return candidates[0]
    candidates = list((labels_root / orientation / "instance_masks" / instance_dir).glob(f"{image_path.name}"))
    if candidates:
        return candidates[0]
    candidates = list((labels_root / orientation / "segmentation_masks").rglob(f"{image_path.name}"))
    return candidates[0] if candidates else None


def classes_from_csv(root: Path) -> dict[int, int]:
    mapping = {}
    for path in root.rglob("defect_classes.csv"):
        with path.open(newline="", encoding="utf-8") as handle:
            for row in csv.reader(handle):
                if len(row) < 2:
                    continue
                try:
                    source_id = int(row[0])
                except ValueError:
                    continue
                target_id = canonical_class(row[1])
                if target_id is not None:
                    mapping[source_id] = target_id
    return mapping or SYNTHETIC_CLASS_TO_ID


def boxes_from_mask(mask_path: Path, class_mapping: dict[int, int]) -> list[tuple[float, float, float, float, int]]:
    import numpy as np

    mask = np.asarray(Image.open(mask_path))
    result = []
    for source_id, target_id in class_mapping.items():
        ys, xs = np.where(mask == source_id)
        if len(xs):
            result.append((float(xs.min()), float(ys.min()), float(xs.max() + 1), float(ys.max() + 1), target_id))
    return result


def iter_synthetic(root: Path) -> Iterable[tuple[Path, str, list[tuple[float, float, float, float, int]]]]:
    mapping = classes_from_csv(root)
    for image_path in sorted(path for path in root.rglob("*.png") if "images" in path.parts):
        mask_path = discover_synthetic_mask(image_path, root)
        boxes = boxes_from_mask(mask_path, mapping) if mask_path else []
        instance_id = next((part for part in image_path.parts if part.startswith("TB_")), image_path.parent.name)
        yield image_path, f"synthetic:{instance_id}", boxes


def build_coco(records: list[tuple[Path, str, list[tuple[float, float, float, float, int]]]], output: Path, source_root: Path) -> None:
    output.mkdir(parents=True, exist_ok=True)
    payloads = {split: {"images": [], "annotations": [], "categories": [{"id": 1, "name": "scratch"}, {"id": 2, "name": "dent"}]} for split in ("train", "validation", "test")}
    counters = {split: [0, 0] for split in payloads}
    manifest = []
    for image_index, (path, group_id, boxes) in enumerate(records, start=1):
        split = group_split(group_id)
        width, height = image_dimensions(path)
        relative_name = f"{group_id.replace(':', '_')}/{image_index:06d}_{path.name}"
        target_path = output / split / relative_name
        target_path.parent.mkdir(parents=True, exist_ok=True)
        target_path.write_bytes(path.read_bytes())
        image_id = image_index
        payloads[split]["images"].append({"id": image_id, "file_name": relative_name, "width": width, "height": height})
        for x_min, y_min, x_max, y_max, category_id in boxes:
            bbox = [max(0.0, x_min), max(0.0, y_min), min(width, x_max) - max(0.0, x_min), min(height, y_max) - max(0.0, y_min)]
            if bbox[2] > 0 and bbox[3] > 0:
                counters[split][1] += 1
                payloads[split]["annotations"].append({"id": counters[split][1], "image_id": image_id, "category_id": category_id, "bbox": bbox, "area": bbox[2] * bbox[3], "iscrowd": 0})
        counters[split][0] += 1
        try:
            source_name = str(path.relative_to(source_root))
        except ValueError:
            source_name = str(path)
        manifest.append({"image": relative_name, "group_id": group_id, "split": split, "boxes": len(boxes), "source": source_name})
    for split, payload in payloads.items():
        (output / f"instances_{split}.json").write_text(json.dumps(payload, indent=2), encoding="utf-8")
    (output / "manifest.json").write_text(json.dumps(manifest, indent=2), encoding="utf-8")
    print(json.dumps({split: {"images": counters[split][0], "annotations": counters[split][1]} for split in counters}, indent=2))


def main() -> None:
    parser = argparse.ArgumentParser(description="Convert SYNOSIS Real and optional Synth archives to grouped COCO splits")
    parser.add_argument("--real-root", type=Path, required=True)
    parser.add_argument("--synthetic-root", type=Path)
    parser.add_argument("--output", type=Path, default=Path("datasets/processed/synosis"))
    args = parser.parse_args()
    records = list(iter_real(args.real_root))
    if args.synthetic_root:
        records.extend(iter_synthetic(args.synthetic_root))
    build_coco(records, args.output, args.real_root.parent)


if __name__ == "__main__":
    main()

