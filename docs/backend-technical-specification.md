# Техническое задание на разработку backend

## 1. Общие сведения

**Проект:** система визуального контроля промышленной продукции.

**Версия документа:** 1.0.

**Статус:** MVP.

**Назначение:** backend должен принимать фотографии деталей, передавать их на асинхронный анализ компьютерным зрением, сохранять результаты проверки и управлять жизненным циклом выявленных несоответствий.

Backend не обучает и не запускает ML-модель внутри основного процесса. Анализ выполняется отдельным Python Worker через брокер сообщений.

## 2. Границы MVP

Backend должен поддерживать:

- аутентификацию пользователей;
- ролевую модель доступа;
- создание визуальной проверки;
- загрузку фотографий в объектное хранилище;
- отправку задания на анализ;
- получение и сохранение результата анализа;
- хранение найденных дефектов и их координат;
- расчёт предварительной критичности по правилам;
- подтверждение или исправление результата инженером;
- создание и обработку несоответствия;
- назначение корректирующего действия;
- аудит изменений;
- поиск похожих подтверждённых случаев;
- healthcheck и технические метрики.

В MVP не входят обучение модели, frontend, интеграция с ERP/MES, автоматическое признание изделия годным и развёртывание в Kubernetes.

## 3. Основной пользовательский сценарий

1. Контролёр создаёт визуальную проверку и указывает тип изделия, операцию и участок.
2. Backend выдаёт ссылку для загрузки фотографии в MinIO.
3. После подтверждения загрузки backend публикует событие `inspection.photo_uploaded.v1`.
4. Python Worker получает событие и выполняет анализ фотографии.
5. Worker публикует результат `inspection.analysis_completed.v1`.
6. Backend сохраняет категории, scores, координаты дефектов и ссылку на размеченное изображение.
7. Инженер по качеству подтверждает или исправляет результат модели.
8. При подтверждении дефекта создаётся несоответствие.
9. Инженер назначает корректирующее действие.
10. Исполнитель выполняет действие, после чего инженер проверяет результат и закрывает несоответствие.

Окончательное решение всегда принимает пользователь с ролью инженера по качеству. Результат модели является рекомендацией.

## 4. Архитектура

Система реализуется как модульный монолит на Go с отдельным Python Worker:

```text
React frontend
       |
       v
Go HTTP API
       |
       +--> PostgreSQL + pgvector
       +--> MinIO
       +--> Transactional Outbox --> NATS JetStream
                                      |
                                      v
                              Python CV Worker
                                      |
                                      +--> analysis.completed event
```

Основные архитектурные решения:

- модульный монолит для бизнес-логики;
- hexagonal/clean architecture внутри backend;
- REST API под префиксом `/api/v1`;
- асинхронное взаимодействие с CV Worker через NATS JetStream;
- Transactional Outbox для публикации событий;
- Inbox и идемпотентные consumers;
- State Machine для проверки переходов статусов;
- RBAC для ограничения доступа;
- Audit Log для истории действий;
- версионирование событий и ML-моделей;
- human-in-the-loop для подтверждения результата.

Полноценный Event Sourcing в MVP не используется. Актуальное состояние хранится в PostgreSQL, события применяются для асинхронного взаимодействия и аудита.

## 5. Технологический стек

### Backend

- Go;
- `net/http` или `chi`;
- PostgreSQL;
- `pgx`;
- `sqlc`;
- `golang-migrate`;
- NATS Go Client;
- MinIO Go SDK;
- JWT;
- OpenAPI;
- `log/slog`;
- OpenTelemetry.

### Computer Vision Worker

- Python;
- PyTorch;
- torchvision;
- OpenCV;
- Pillow;
- NumPy;
- Albumentations;
- `nats-py`;
- MinIO Python SDK.

### Инфраструктура

- Docker Compose;
- PostgreSQL с расширением `pgvector`;
- NATS JetStream;
- MinIO;
- OpenTelemetry;
- Prometheus и Jaeger — опционально для MVP.

## 6. Роли пользователей

### Контролёр

- создаёт визуальную проверку;
- загружает фотографии;
- просматривает результаты анализа.

### Инженер по качеству

- подтверждает или исправляет прогноз модели;
- задаёт критичность;
- создаёт и закрывает несоответствия;
- назначает корректирующие действия.

### Исполнитель

- просматривает назначенные действия;
- отмечает выполнение действия.

### Администратор

- управляет пользователями и ролями;
- управляет справочниками категорий и участков.

## 7. Жизненный цикл сущностей

### Визуальная проверка

```text
CREATED -> WAITING_ANALYSIS -> ANALYZED -> REVIEWED
```

### Несоответствие

```text
REGISTERED -> UNDER_REVIEW -> ACTION_ASSIGNED -> VERIFICATION -> CLOSED
```

Из `VERIFICATION` разрешён возврат в `ACTION_ASSIGNED`, если корректирующее действие не дало результата.

Backend должен отклонять недопустимые переходы с HTTP-кодом `409 Conflict`.

## 8. Модель данных

### `users`

```text
id
login
password_hash
role_id
is_active
created_at
```

### `roles`

```text
id
code
name
```

### `inspections`

```text
id
product_type
product_number
workshop
operation
status
created_by
created_at
updated_at
```

### `inspection_images`

```text
id
inspection_id
object_key
mime_type
width
height
size_bytes
checksum
created_at
```

### `analysis_results`

```text
id
inspection_id
image_id
model_name
model_version
status
has_visible_defect
overall_score
annotated_object_key
error_message
created_at
completed_at
```

### `defect_detections`

```text
id
analysis_result_id
category
score
x_min
y_min
x_max
y_max
area_ratio
embedding
```

`embedding` используется для поиска похожих случаев через `pgvector`.

### `nonconformities`

```text
id
inspection_id
category
severity
status
description
assigned_to
created_at
updated_at
closed_at
```

### Дополнительные таблицы

```text
corrective_actions
status_history
audit_log
outbox_events
inbox_events
```

Изображения не хранятся в PostgreSQL. В базе хранится только ссылка на объект в MinIO, MIME type, размер и checksum.

## 9. REST API

Все endpoints имеют префикс `/api/v1`.

### Аутентификация

```http
POST /api/v1/auth/login
```

Возвращает JWT access token.

### Визуальные проверки

```http
POST /api/v1/inspections
GET  /api/v1/inspections
GET  /api/v1/inspections/{inspection_id}
```

### Загрузка изображений

```http
POST /api/v1/inspections/{inspection_id}/images/presign
POST /api/v1/inspections/{inspection_id}/images/{image_id}/complete
GET  /api/v1/inspections/{inspection_id}/images/{image_id}
```

Рекомендуемый процесс загрузки:

1. Backend создаёт запись изображения.
2. Backend выдаёт presigned URL.
3. Клиент загружает файл напрямую в MinIO.
4. Клиент вызывает `complete`.
5. Backend проверяет наличие объекта и публикует событие анализа.

### Результаты анализа

```http
GET  /api/v1/inspections/{inspection_id}/analysis
POST /api/v1/inspections/{inspection_id}/review
GET  /api/v1/inspections/{inspection_id}/similar
```

### Несоответствия

```http
POST /api/v1/nonconformities
GET  /api/v1/nonconformities
GET  /api/v1/nonconformities/{id}
POST /api/v1/nonconformities/{id}/transitions
GET  /api/v1/nonconformities/{id}/history
```

### Корректирующие действия

```http
POST /api/v1/nonconformities/{id}/actions
POST /api/v1/actions/{id}/complete
POST /api/v1/actions/{id}/verify
```

### Служебные endpoints

```http
GET /health/live
GET /health/ready
GET /metrics
```

## 10. События

### Список событий

```text
inspection.photo_uploaded.v1
inspection.analysis_completed.v1
inspection.reviewed.v1
nonconformity.created.v1
nonconformity.status_changed.v1
corrective_action.completed.v1
```

### Общий формат

```json
{
  "event_id": "uuid",
  "event_type": "inspection.photo_uploaded.v1",
  "aggregate_id": "uuid",
  "correlation_id": "uuid",
  "occurred_at": "2026-10-06T10:00:00Z",
  "payload": {}
}
```

### `inspection.photo_uploaded.v1`

```json
{
  "inspection_id": "uuid",
  "image_id": "uuid",
  "object_key": "inspections/.../original.jpg",
  "product_type": "metal_part",
  "operation": "machining"
}
```

### `inspection.analysis_completed.v1`

```json
{
  "inspection_id": "uuid",
  "image_id": "uuid",
  "model_name": "surface-defect-detector",
  "model_version": "0.1.0",
  "has_visible_defect": true,
  "detections": [
    {
      "category": "scratch",
      "score": 0.91,
      "bbox": [120, 80, 420, 260],
      "area_ratio": 0.04
    }
  ],
  "annotated_object_key": "inspections/.../annotated.jpg"
}
```

Все consumers должны быть идемпотентными. Повторная доставка события с уже обработанным `event_id` не должна создавать дубликаты.

## 11. Расчёт критичности

В MVP критичность рассчитывается правилами backend, а не отдельной ML-моделью:

```text
категория дефекта
+ площадь дефектной области
+ тип изделия
+ операция
→ LOW / MEDIUM / HIGH / REVIEW_REQUIRED
```

Если данных недостаточно, назначается `REVIEW_REQUIRED`. Инженер по качеству может изменить результат. Исходный расчёт и окончательное решение должны сохраняться отдельно.

## 12. Требования к файлам

- допустимые форматы: JPEG и PNG;
- максимальный размер: 10 МБ;
- проверка MIME type и сигнатуры файла;
- проверка ширины и высоты;
- ограничение количества изображений на одну проверку;
- хранение оригинального и размеченного изображений;
- использование checksum для контроля целостности;
- запрет выполнения загруженных файлов.

## 13. Формат ошибок

```json
{
  "code": "invalid_status_transition",
  "message": "Переход в данный статус невозможен",
  "request_id": "uuid",
  "details": {}
}
```

Используемые HTTP-коды:

```text
400 — некорректные входные данные
401 — пользователь не авторизован
403 — недостаточно прав
404 — объект не найден
409 — конфликт состояния или повторная операция
422 — ошибка бизнес-валидации
500 — внутренняя ошибка
```

## 14. Нефункциональные требования

- все даты передаются в UTC в формате RFC 3339;
- API версионируется через `/api/v1`;
- запросы имеют `request_id`;
- события имеют `event_id` и `correlation_id`;
- секреты не хранятся в Git;
- конфигурация загружается из переменных окружения;
- операции изменения данных записываются в audit log;
- API должен корректно работать после перезапуска backend;
- потеря CV Worker не должна блокировать регистрацию проверки;
- повторная обработка события не должна менять данные повторно;
- API и Worker запускаются через Docker Compose.

## 15. Тестирование

### Unit-тесты

Проверяются:

- переходы статусов;
- RBAC;
- расчёт критичности;
- валидация сущностей;
- идемпотентность обработчиков;
- преобразование результата анализа.

### Integration-тесты

Проверяются реальные PostgreSQL, NATS и MinIO:

- создание записи и Outbox-события в одной транзакции;
- публикация события;
- обработка результата анализа;
- повторная доставка;
- восстановление после рестарта Worker.

### Contract-тесты

Проверяются:

- соответствие REST API OpenAPI;
- соответствие событий JSON Schema;
- совместимость Go backend и Python Worker.

### Основной E2E-сценарий

```text
Авторизация
  → создание проверки
  → загрузка фото
  → получение результата анализа
  → подтверждение инженером
  → создание несоответствия
  → назначение действия
  → выполнение действия
  → проверка
  → закрытие
```

## 16. Критерии приёмки

Backend считается готовым, если:

- проект запускается через Docker Compose;
- миграции применяются воспроизводимо;
- можно создать визуальную проверку;
- фотография загружается в MinIO;
- событие анализа публикуется через Outbox;
- CV Worker получает событие;
- результат анализа сохраняется в PostgreSQL;
- повторное событие не создаёт дубликат;
- инженер может подтвердить или исправить прогноз;
- можно создать и закрыть несоответствие;
- все действия отображаются в аудите;
- доступ ограничен ролями;
- OpenAPI-описание актуально;
- основной E2E-сценарий проходит успешно;
- запуск и конфигурация описаны в README.
