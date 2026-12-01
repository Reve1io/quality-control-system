# CV Worker

Python/PyTorch worker для SYNOSIS и контракта `inspection.analysis_completed.v1`. Модель обнаруживает два класса дефектов на обработанных алюминиевых поверхностях.

## Локальный запуск

Распакуйте `Real.zip` и, при необходимости, `SynthPreprocess_CNR0_05.zip` в `datasets/raw/synosis/`. Примеры команд выполняются из корня репозитория.

```powershell
docker build -t quality-control-cv-worker ./cv-worker
docker run --rm -v "${PWD}:/workspace" -w /workspace quality-control-cv-worker `
  python cv-worker/training/import_synosis.py `
  --real-root /workspace/datasets/raw/synosis/real/150_annotated `
  --output /workspace/datasets/processed/synosis
```

Если архив содержит синтетическую часть, добавьте `--synthetic-root /app/datasets/raw/synosis/synthetic`. Импорт делает групповой split по физическому объекту и сохраняет COCO-аннотации в `datasets/processed/synosis`.

Установка зависимостей вне Docker:

```powershell
pip install -r cv-worker/requirements.txt
$env:PYTHONPATH = (Resolve-Path cv-worker).Path
python -m training.train --dataset datasets/processed/synosis --epochs 20
```

Для сравнения экспериментов сохраните два checkpoint. Модель A обучается только на `train_real`. Модель B обучается на `train_real` с добавлением синтетического split, подготовленного тем же импортом. Общий `validation` и `test` должны содержать независимые физические детали.

Инференс:

```powershell
python -m src.infer datasets/test/example.png `
  --checkpoint cv-worker/models/surface-defect-detector.pt `
  --output-json artifacts/analysis.json `
  --annotated artifacts/annotated.png
```

Результат содержит `scratch` и `dent`, score, рамку в пикселях исходного изображения, `area_ratio`, `has_visible_defect` и ссылку на размеченный файл. Критичность дефекта рассчитывается backend и не является предсказанием этой модели.

## Обучение и проверка

Перед первым полным прогоном проверьте импорт и визуальное наложение рамок. Затем запустите малый overfit-тест на 16–32 изображениях. После проверки разметки обучите A и B с одинаковыми seed, гиперпараметрами и бюджетом шагов. `train.py` сохраняет лучший checkpoint по validation loss и последний checkpoint для возобновления. Для итогового отчёта дополнительно посчитайте AP50, mAP@[.50:.95], precision, recall и ложные тревоги на чистых кадрах.

Команда оценки:

```powershell
python -m training.evaluate `
  --dataset datasets/processed/synosis `
  --checkpoint cv-worker/models/surface-defect-detector.pt `
  --split test `
  --output artifacts/metrics.json
```

