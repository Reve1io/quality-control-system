# Dataset layout

The MVP uses the SYNOSIS dataset from Fraunhofer ITWM. Download `Real.zip` and optionally `SynthPreprocess_CNR0_05.zip` from the [official Fordatis record](https://fordatis.fraunhofer.de/handle/fordatis/420?locale=en). The record metadata links to the MIT license. Keep the original archives outside Git and record their SHA-256 checksums in the experiment manifest.

Recommended local layout:

```text
datasets/raw/synosis/real/150_annotated/...
datasets/raw/synosis/synthetic/...
datasets/processed/synosis/
```

The importer reads the real `.bbox` files with coordinates `[x_min, y_min, x_max, y_max, cls_name]`. It maps `scratch` and `irr_scratch` to `scratch`, maps `dent` to `dent`, and ignores unsupported `uncategorized` annotations until they are reviewed. Synthetic labels are read from indexed masks and the class configuration. Each physical object is kept in one split.

```powershell
docker run --rm -v "${PWD}:/workspace" -w /workspace quality-control-cv-worker `
  python cv-worker/training/import_synosis.py `
  --real-root /workspace/datasets/raw/synosis/real/150_annotated `
  --synthetic-root /workspace/datasets/raw/synosis/synthetic `
  --output /workspace/datasets/processed/synosis
```

The resulting COCO files are `instances_train.json`, `instances_validation.json` and `instances_test.json`. The accompanying `manifest.json` stores the source path, physical-object group, split and number of accepted boxes for every image.

