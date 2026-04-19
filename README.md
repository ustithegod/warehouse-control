# Warehouse Control

Сервис для учёта складских позиций с JWT-авторизацией, ролевым доступом и историей изменений через PostgreSQL triggers.

## Что реализовано

- `POST /auth/token` для выпуска JWT по `user_id` и `role`
- `POST /items` для создания позиции
- `GET /items` для списка позиций
- `GET /items/{id}` для одной позиции
- `PUT /items/{id}` для обновления позиции
- `DELETE /items/{id}` для удаления позиции
- `GET /history` для просмотра аудита
- `GET /history/export` для экспорта истории в CSV
- роли `admin`, `manager`, `viewer`
- аудит через триггер PostgreSQL с `old_data` и `new_data`
- простой frontend в стиле `sales-tracker`

## Ролевая модель

- `admin` — полный доступ, включая удаление и историю
- `manager` — создание, просмотр и редактирование позиций
- `viewer` — только просмотр позиций

## Модель item

- `name`
- `sku`
- `quantity`
- `location`
- `description`

## История

Триггер читает значения `app.user_id` и `app.user_role` из PostgreSQL session settings, которые сервис выставляет через `SET LOCAL` внутри транзакции перед `INSERT`, `UPDATE` и `DELETE`.

## Быстрый старт

1. Скопируйте `.env.example` в `.env`.
2. Выполните:

```bash
docker compose up --build
```

API будет доступен на `http://localhost:8080`.
UI будет доступен на `http://localhost:5173`.

## Интерфейс

Во frontend можно:

- войти как `admin`, `manager` или `viewer`
- просматривать список товаров
- добавлять и редактировать товары при роли `admin` или `manager`
- удалять товары при роли `admin`
- смотреть историю изменений по конкретному товару в отдельной таблице при роли `admin`
- экспортировать историю в CSV

## Локальный запуск без Docker

1. Поднимите PostgreSQL и примените миграции.
2. Заполните `.env`.
3. Запустите сервис:

```bash
go run ./cmd/server --config ./config/local.yaml
```

## Получение токена

```bash
curl -X POST http://localhost:8080/auth/token \
  -H 'Content-Type: application/json' \
  -d '{"user_id":"alice","role":"admin"}'
```

## Примеры запросов

```bash
curl http://localhost:8080/items \
  -H "Authorization: Bearer <TOKEN>"
```

```bash
curl -X POST http://localhost:8080/items \
  -H "Authorization: Bearer <TOKEN>" \
  -H 'Content-Type: application/json' \
  -d '{
    "name":"Box of bolts",
    "sku":"BOLTS-001",
    "quantity":120,
    "location":"A-01",
    "description":"Main fasteners stock"
  }'
```

## Фильтры

`GET /items`:

- `search`
- `limit`
- `offset`

`GET /history` и `GET /history/export`:

- `item_id`
- `actor_id`
- `action`
- `from`
- `to`
- `limit`
- `offset`
