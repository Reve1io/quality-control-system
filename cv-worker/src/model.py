from __future__ import annotations

from pathlib import Path
from typing import Any

import torch
from torchvision.models.detection import (
    FasterRCNN_MobileNet_V3_Large_320_FPN_Weights,
    fasterrcnn_mobilenet_v3_large_320_fpn,
)
from torchvision.models import MobileNet_V3_Large_Weights
from torchvision.models.detection.faster_rcnn import FastRCNNPredictor

from . import CLASS_NAMES


def build_model(num_classes: int = len(CLASS_NAMES), pretrained: bool = True) -> torch.nn.Module:
    weights = FasterRCNN_MobileNet_V3_Large_320_FPN_Weights.DEFAULT if pretrained else None
    backbone_weights = MobileNet_V3_Large_Weights.DEFAULT if pretrained else None
    model = fasterrcnn_mobilenet_v3_large_320_fpn(weights=weights, weights_backbone=backbone_weights, num_classes=None)
    in_features = model.roi_heads.box_predictor.cls_score.in_features
    model.roi_heads.box_predictor = FastRCNNPredictor(in_features, num_classes)
    return model


def load_checkpoint(path: str | Path, device: torch.device) -> tuple[torch.nn.Module, dict[str, Any]]:
    checkpoint = torch.load(path, map_location=device, weights_only=False)
    metadata = checkpoint.get("metadata", {})
    model = build_model(num_classes=len(metadata.get("classes", CLASS_NAMES)), pretrained=False)
    model.load_state_dict(checkpoint.get("model_state", checkpoint))
    model.to(device)
    model.eval()
    return model, metadata

