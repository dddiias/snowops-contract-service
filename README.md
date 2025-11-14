# Contract Service

Contract-service отвечает за управление контрактами (договорами) на уборку снега. Он использует PostgreSQL и предоставляет REST API, защищённый JWT-токенами, выпускаемыми `auth-service`.

## Highlights

- Derived fields (`contract_ui_status`, `contract_result`, `payable_amount`, `budget_exceeded`, `volume_progress`) are calculated for every contract response based on the accumulated `contract_usage`.
- Contracts are immutable after they are created to mirror the PDF requirements; no PATCH or DELETE endpoints exist in this service.
- The global `ticket` table now has a mandatory `contract_id` foreign key. Binding happens exactly once via `PUT /tickets/:ticket_id/contract`.
- Each trip volume is reported through `POST /trips/usage`, which updates both `contract_usage` and the immutable `trip_usage_log`.

## Возможности

- CRUD для `contracts` (контракты) с контролем доступа:
  - Акимат/ТОО — создание и редактирование контрактов, просмотр своих контрактов.
  - Подрядчики — просмотр своих контрактов.
  - Водители — нет доступа.
- Отслеживание использования контрактов через `contract_usage`:
  - Накопленный объём вывезенного снега (`total_volume_m3`)
  - Накопленная стоимость (`total_cost`)
- Фильтрация по подрядчику, типу работ, статусу активности.

## Структура данных

### Contract (Контракт)
- `contractor_id` — подрядчик (CONTRACTOR)
- `created_by_org` — кто создал (Акимат/ТОО)
- `work_type` — тип работ: `road`, `sidewalk`, `yard`
- `price_per_m3` — цена за кубометр
- `budget_total` — максимальная сумма по договору
- `minimal_volume_m3` — минимальный обязательный объём вывоза
- `start_at`, `end_at` — период действия контракта

### Contract Usage (Использование контракта)
- `total_volume_m3` — накопленный объём
- `total_cost` — накопленная стоимость

## Запуск локально

```bash
# поднять Postgres
cd deploy
docker compose up -d

# запустить сервис
cd ..
APP_ENV=development \
DB_DSN="postgres://postgres:postgres@localhost:5434/contract_db?sslmode=disable" \
JWT_ACCESS_SECRET="secret-key" \
HTTP_HOST=0.0.0.0 \
HTTP_PORT=7082 \
go run ./cmd/contract-service
```

### Переменные окружения

| Переменная             | Описание                                      | Значение по умолчанию              |
|------------------------|-----------------------------------------------|------------------------------------|
| `APP_ENV`              | окружение (`development`, `production`)       | `development`                      |
| `HTTP_HOST`            | хост для HTTP сервера                         | `0.0.0.0`                          |
| `HTTP_PORT`            | порт для HTTP сервера                         | `7082`                             |
| `DB_DSN`               | строка подключения к PostgreSQL               | обязательная                       |
| `DB_MAX_OPEN_CONNS`    | максимальное количество открытых соединений   | `25`                               |
| `DB_MAX_IDLE_CONNS`    | максимальное количество простаивающих соединений | `10`                            |
| `DB_CONN_MAX_LIFETIME` | максимальное время жизни соединения           | `1h`                               |
| `JWT_ACCESS_SECRET`    | секретный ключ для проверки JWT токенов       | обязательная                       |

## API Endpoints

Все эндпоинты требуют JWT аутентификацию через заголовок `Authorization: Bearer <token>`.

### Health Check

#### GET /healthz
Проверка работоспособности сервера (без аутентификации)

**Ответ:**
```json
{
  "status": "ok"
}
```

### Контракты

#### GET /contracts
Получить список контрактов

- `contractor_id` (optional) — фильтр по подрядчику
- `work_type` (optional) — фильтр по типу работ (`road`, `sidewalk`, `yard`)
- `only_active` (optional) — только активные контракты (`true`/`false`)

**Ответ:**
```json
{
  "data": [
    {
      "id": "uuid",
      "contractor_id": "uuid",
      "created_by_org_id": "uuid",
      "name": "Контракт на уборку дорог",
      "work_type": "road",
      "price_per_m3": 1500.00,
      "budget_total": 1000000.00,
      "minimal_volume_m3": 500.00,
      "start_at": "2024-01-01T00:00:00Z",
      "end_at": "2024-12-31T23:59:59Z",
      "is_active": true,
      "created_at": "2024-01-01T00:00:00Z",
      "usage": {
        "total_volume_m3": 250.50,
        "total_cost": 375750.00
      }
    }
  ]
}
```

#### POST /contracts
Создать новый контракт (только для Акимата/ТОО)

**Тело запроса:**
```json
{
  "contractor_id": "uuid",
  "name": "Контракт на уборку дорог",
  "work_type": "road",
  "price_per_m3": 1500.00,
  "budget_total": 1000000.00,
  "minimal_volume_m3": 500.00,
  "start_at": "2024-01-01T00:00:00Z",
  "end_at": "2024-12-31T23:59:59Z",
  "is_active": true
}
```

**Ответ:** 201 Created с созданным контрактом

#### GET /contracts/:id
Получить контракт по ID


**Ответ:** 200 OK с контрактом

> Contracts are immutable after creation. ????? ????????? ??????????? ????????? ?????? ????????.

### PUT /tickets/:ticket_id/contract
????????? ?????? ? ????????? (?????? ???????).

**???????:** `KGU_ADMIN`

```json
{
  "contract_id": "uuid"
}
```

**???'????':** 200 OK

### POST /trips/usage
????????? ?????, ??????? ???????? `contract_usage`.

**???????:** `KGU_ADMIN`, `AKIMAT_ADMIN`

```json
{
  "trip_id": "uuid",
  "ticket_id": "uuid",
  "detected_volume_m3": 25.5
}
```

**???'????':** 201 Created (409 ????? ???????????? trip_id) ????? ????????? ??????????? ????????? ?????? ????????.

## Права доступа

- **KGU_ADMIN**: ?????? ?????? ? ?????? ?????????? ? ???????????? ????, ??????? ????? ????????? ????? ???????? (????? ???????? ?????? ??????).
- **AKIMAT_ADMIN**: ????? ??? ????????? ?? ???? ????????, ?? ??? ???????? ?????????.
- **CONTRACTOR_ADMIN**: ????? ?????? ???? ????????? (`contractor_id = organization.id`).
- **TOO_ADMIN / DRIVER**: ?????? ? ??????? Contracts ??????????? (API ?????????? 403).

## Role Matrix (EN)

- **KGU_ADMIN** – full access: creates contracts, links tickets, records trip usage (the only role allowed to mutate data).
- **AKIMAT_ADMIN** – read-only for contracts, but allowed to record trip usage events.
- **CONTRACTOR_ADMIN** – read-only scope limited to contracts where `contractor_id = organization.id`.
- **TOO_ADMIN / DRIVER** – no access to the Contract Service APIs (403).

