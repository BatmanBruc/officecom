# OfficeCom Manager

Приложение для IT-компании: заказы на услуги, роли **клиент / менеджер / инженер /
администратор**, компетенции инженеров и публичная ссылка на статус заказа.

Монорепозиторий:

```
backend/    Go + PostgreSQL + GORM
frontend/   Vue 3 + TypeScript + Tailwind CSS + Capacitor, все роли
docs/       анализ предметной области и контракт API
```

Отдельной админки больше нет: её функции перенесены в единый frontend.

## Статус

- **Backend** — PostgreSQL, миграции, JWT-авторизация, пользователи и компетенции,
  каталог услуг, заказы, публичная карточка, первый администратор, очистка токенов.
- **Frontend** — подключён к API: вход/регистрация, заказы, каталог, команда,
  компетенции, пользователи, действия по ролям, публичная страница.
- **Осталось** — уведомления, почтовая доставка сброса пароля,
  интеграционные и e2e-тесты.

## Быстрый старт

### 1. PostgreSQL

```bash
docker compose up -d db
```

### 2. Backend

```bash
cd backend
cp .env.example .env
go run ./cmd/migrate
go run ./cmd/create-admin -email admin@example.com -password 'change-me-please' -last-name 'Администратор' -first-name 'Системный'
go run ./cmd/api
```

Проверка:

```bash
curl http://localhost:8080/health
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

### 3. Frontend

```bash
cd frontend
npm install
npm run dev
```

Откройте http://localhost:5173. Вход — под любым созданным пользователем:
администратором, менеджером, инженером или клиентом. Публичная карточка заказа
открывается по ссылке `/order/:token` без входа.

### 4. Всё в Docker

```bash
docker compose up -d --build
```

Поднимаются БД, API и frontend. Frontend доступен на
`http://localhost:5175`, API — на `http://localhost:8080`.

Перезапуск всех сервисов:

```bash
docker compose restart
```

## Порты

| Сервис | Адрес |
| --- | --- |
| Frontend (Vite) | http://localhost:5173 |
| Frontend (Docker) | http://localhost:5175 |
| Backend API | http://localhost:8080 |
| PostgreSQL | localhost:5432 |

## Импорт заказов

API-контейнер каждые 30 секунд забирает JSON с внешнего сервера:

```text
http://host.docker.internal:8282/uploadOrders
```

Внутри Docker `host.docker.internal` указывает на компьютер с запущенным
источником. Локальный backend по умолчанию использует
`http://localhost:8282/uploadOrders`. Адрес и период задаются через
`UPLOAD_ORDERS_URL` и `UPLOAD_INTERVAL`.

Ожидаемый JSON (можно вернуть как один объект заказа, так и массив
`orders` — импортёр поддерживает оба варианта):

```json
{
  "id": "0000271-20220810",
  "number": "0000271",
  "created_at": "2022-08-10T00:00:00+10:00",
  "client": "Василега Александр Валерьевич",
  "client_phone": null,
  "status_code": 9,
  "master": "master",
  "equipment": [
    {
      "name": "МФУ",
      "model": "PANASONIK MB 2000",
      "serial_number": null,
      "barcode": "0000271",
      "comment": null
    }
  ]
}
```

## Импорт номенклатуры

Номенклатура загружается только по запросу — кнопкой **«Загрузить товары из 1С»**
на странице товаров или через API:

```http
POST /api/v1/products/import-from-1c
```

Доступно менеджеру и администратору. Источник:

```text
http://host.docker.internal:8282/uploadNomenclature
```

Адрес задаётся через `UPLOAD_NOMENCLATURE_URL`. Автоматический опрос
отключён. Позиции с признаком услуги записываются в `services`, остальные —
в `products`. Группы товаров создаются как типы товаров по ID группы; штрихкод
из выгрузки сохраняется в отдельном поле товара `external_barcode`.

## Роли

- **Клиент** — регистрируется сам, создаёт заказы и следит за статусом.
- **Менеджер** — ведёт заказы, каталог, команду и может создавать клиентов,
  менеджеров и инженеров.
- **Инженер** — выполняет назначенные заказы по своим компетенциям.
- **Администратор** — полный доступ; управляет пользователями, каталогом и
  заказами. Создаётся только CLI `cmd/create-admin`, не через API.

## Документация

- [Анализ предметной области](docs/analysis.md)
- [Контракт API v1](docs/api.md)
- [Backlog](docs/backlog.md)
- [Backend README](backend/README.md)
- [Frontend README](frontend/README.md)

## Дальше

1. Уведомления: обработчики и генерация при событиях заказа.
2. Приглашения сотрудников, верификация email, почтовая доставка.
3. Интеграционные тесты и CI.

## Разработка

```bash
# backend
cd backend && go test ./... && go vet ./...

# frontend
cd frontend && npm run typecheck && npm run build
```
