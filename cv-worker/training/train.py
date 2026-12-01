from __future__ import annotations

import argparse
import json
import random
from pathlib import Path

import numpy as np
import torch
from torch.utils.data import DataLoader
from tqdm import tqdm

from src import CLASS_NAMES, MODEL_NAME, MODEL_VERSION
from src.model import build_model
from training.dataset import CocoDetectionDataset, collate_fn


def seed_everything(seed: int) -> None:
    random.seed(seed)
    np.random.seed(seed)
    torch.manual_seed(seed)
    if torch.cuda.is_available():
        torch.cuda.manual_seed_all(seed)


def loss_for_dataset(model, loader, device: torch.device) -> float:
    was_training = model.training
    model.train()
    total = 0.0
    batches = 0
    with torch.no_grad():
        for images, targets in loader:
            losses = model([image.to(device) for image in images], [{key: value.to(device) for key, value in target.items()} for target in targets])
            total += float(sum(losses.values()).item())
            batches += 1
    model.train(was_training)
    return total / max(batches, 1)


def train(args: argparse.Namespace) -> None:
    seed_everything(args.seed)
    device = torch.device(args.device or ("cuda" if torch.cuda.is_available() else "cpu"))
    root = Path(args.dataset)
    train_set = CocoDetectionDataset(root / "train", root / "instances_train.json", train=True)
    validation_root = Path(args.validation_dataset) if args.validation_dataset else root
    validation_set = CocoDetectionDataset(validation_root / "validation", validation_root / "instances_validation.json")
    if args.max_train_images and args.max_train_images < len(train_set):
        train_set.image_ids = train_set.image_ids[:args.max_train_images]
    train_loader = DataLoader(train_set, batch_size=args.batch_size, shuffle=True, num_workers=args.workers, collate_fn=collate_fn)
    validation_loader = DataLoader(validation_set, batch_size=args.batch_size, shuffle=False, num_workers=args.workers, collate_fn=collate_fn)
    model = build_model(pretrained=not args.no_pretrained).to(device)
    optimizer = torch.optim.SGD([parameter for parameter in model.parameters() if parameter.requires_grad], lr=args.learning_rate, momentum=0.9, weight_decay=1e-4)
    scheduler = torch.optim.lr_scheduler.StepLR(optimizer, step_size=max(args.epochs // 3, 1), gamma=0.1)
    output = Path(args.output)
    output.parent.mkdir(parents=True, exist_ok=True)
    best_loss = float("inf")
    history = []
    for epoch in range(1, args.epochs + 1):
        model.train()
        running = 0.0
        for images, targets in tqdm(train_loader, desc=f"epoch {epoch}/{args.epochs}"):
            images = [image.to(device) for image in images]
            targets = [{key: value.to(device) for key, value in target.items()} for target in targets]
            losses = model(images, targets)
            loss = sum(losses.values())
            optimizer.zero_grad(set_to_none=True)
            loss.backward()
            torch.nn.utils.clip_grad_norm_(model.parameters(), 5.0)
            optimizer.step()
            running += float(loss.item())
        scheduler.step()
        train_loss = running / max(len(train_loader), 1)
        validation_loss = loss_for_dataset(model, validation_loader, device)
        history.append({"epoch": epoch, "train_loss": train_loss, "validation_loss": validation_loss})
        checkpoint = {"model_state": model.state_dict(), "metadata": {"model_name": MODEL_NAME, "model_version": MODEL_VERSION, "classes": CLASS_NAMES, "seed": args.seed, "epoch": epoch}}
        torch.save(checkpoint, output.with_name(output.stem + "_last.pt"))
        if validation_loss < best_loss:
            best_loss = validation_loss
            torch.save(checkpoint, output)
        print(json.dumps(history[-1]))
    output.with_suffix(".history.json").write_text(json.dumps(history, indent=2), encoding="utf-8")
    print(f"best checkpoint: {output} on {device}")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--dataset", type=Path, default=Path("datasets/processed/synosis"))
    parser.add_argument("--validation-dataset", type=Path)
    parser.add_argument("--output", type=Path, default=Path("cv-worker/models/surface-defect-detector.pt"))
    parser.add_argument("--epochs", type=int, default=20)
    parser.add_argument("--batch-size", type=int, default=2)
    parser.add_argument("--workers", type=int, default=0)
    parser.add_argument("--learning-rate", type=float, default=0.005)
    parser.add_argument("--seed", type=int, default=42)
    parser.add_argument("--max-train-images", type=int)
    parser.add_argument("--device")
    parser.add_argument("--no-pretrained", action="store_true")
    train(parser.parse_args())


if __name__ == "__main__":
    main()

