# OfficeCom Manager — backend

Серверная часть на **Go + PostgreSQL + GORM**: заказы на IT-услуги, роли
«клиент / инженер / менеджер / администратор», компетенции инженеров и публичные ссылки на
статус заказа.

## Стек

- Go 1.26+
- PostgreSQL 17
- GORM + `gorm.io/driver/postgres`
- Gin (роутер) + `gin-contrib/cors`, JWT (`golang-jwt/jwt/v5`), slog (логи),
  godotenv (локальный `.env`)

## Структура

```
cmd/
  api/        — точка входа HTTP-сервера
  migrate/    — применение базовой схемы и SQL-миграций
internal/
  config/     — конфигурация из переменных окружения
  database/   — подключение к PostgreSQL, миграции
  domain/     — сущности, enum'ы, инварианты
  auth/       — выпуск и проверка JWT access-токенов
  repository/ — GORM-репозитории для всех таблиц
  service/    — бизнес-логика и оркестрация репозиториев
  httpapi/
    handlers/   — health/readiness, заглушки бизнес-эндпоинтов
    middleware/ — CORS, request-id, auth, ролевые guard'ы, логирование, timeout, recovery
    response/   — единый JSON-формат ответов и ошибок
    router/     — сборка Gin-роутера и таблица маршрутов
  logging/    — настройка slog
```

`repository` реализован: интерфейсы и GORM-адаптеры для `users`, `services`,
`orders`, `order_items`, `order_status_histories`, `notifications`,
`refresh_tokens`, `password_reset_tokens`; для join-таблицы
`engineer_competencies` — отдельный `CompetencyRepository`. В `service` реализован `OrderService`; остальные
сервисы появятся по мере подключения обработчиков. HTTP-слой не должен
работать с GORM напрямую.

## Repository layer

```go
repos := repository.New(db)

repos.Users.FindByEmail(ctx, email)
repos.Services.List(ctx, repository.ServiceFilter{ActiveOnly: true})
repos.Orders.List(ctx, repository.OrderFilter{Status: &status})
repos.Notifications.CountUnread(ctx, userID)
```

- Все методы принимают `context.Context` и используют `db.WithContext`.
- Списки возвращают `([]T, total, error)`; пагинация — `repository.Page`
  (`Limit` по умолчанию 20, максимум 100).
- Ошибки приводятся к `repository.ErrNotFound`, `ErrConflict`,
  `ErrInvalidReference`.
- `OrderRepository` создаёт заказ вместе с позициями в транзакции; для чтения
  подгружает позиции, услуги, участников и историю статусов.
- `NotificationRepository` умеет список, unread-count, отметку одного/всех
  прочитанными.
- `RefreshTokenRepository` — поиск активного токена, отзыв, очистка истёкших.
- `UserRepository` — CRUD пользователей; `CompetencyRepository` отдельно управляет
  join-таблицей `engineer_competencies`, проверяя существование услуг и заменяя
  набор компетенций в транзакции.

## Catalog service

`service.NewCatalogService(services)` реализует:

- `ListServices` — активные услуги по умолчанию; менеджер/администратор может
  запросить и неактивные; поиск и пагинация;
- `GetService` — карточка услуги; неактивную видят только менеджер/администратор;
- `CreateService` — создание с проверкой slug, цены, валюты и схемы опций;
- `UpdateService` — частичное изменение, включая полную замену `options`;
- удаления нет: услуга деактивируется через `is_active=false`.

Схема опций (`services.options`, JSONB) валидируется доменом: уникальные ключи,
`select` с непустыми `choices`, допустимые типы. Тесты —
`catalog_service_test.go`.

## Order service

`service.NewOrderService(orders, users, services, competencies)` реализует:

- `Create` — корзина из нескольких услуг, проверка обязательных опций и
  вариантов, расчёт `unit_price`/`total_price`, снимок названий и опций,
  начальная запись истории;
- `List` — ролевая выборка: клиент видит свои, инженер — назначенные, менеджер и
  администратор — все с фильтрами;
- `Get` — доступ владельцу, назначенному инженеру или инженеру с подходящими
  компетенциями для нового заказа;
- `Take` — инженер берёт новый заказ, проверяются компетенции по всем позициям;
- `Assign` — менеджер назначает активного инженера; статус заказа не меняется,
  инженер сам переводит заказ в работу через `Take`;
- `ClaimForProcessing` — менеджер берёт заказ на оформление: назначается
  `manager_id`, статус остаётся `new`, повторный вызов идемпотентен;
- `Complete` — завершение заказа инженером или менеджером; переводит в `ready`;
- `SetStatus` — ручная смена статуса менеджером или администратором с проверкой
  допустимого перехода; статусы: `1 new`, `3 ready_for_work`, `4 waiting`,
  `5 return_to_client`, `6 issued`, `7 ready`, `8 return_from_client`,
  `9 in_work`;
- `CompleteItem` — отметка отдельной услуги выполненной; требует непустое
  описание `work_done`, доступна назначенному инженеру, менеджеру и
  администратору;
- `Cancel` — отмена клиентом (только новый) или менеджером; оплаченный заказ
  отменить нельзя без возврата;
- `ConfirmPayment` — подтверждение наличных, идемпотентно для уже оплаченного.

Создание заказа и переходы статусов пишут историю; для переходов используется
`OrderRepository.UpdateWithHistory` в транзакции. Уведомления пока не
генерируются. Тесты сервиса — на фейковых репозиториях
([order_service_test.go](internal/service/order_service_test.go)).

## Быстрый старт

```bash
# 1. PostgreSQL
docker compose -f ../docker-compose.yml up -d db

# 2. Конфигурация
cp .env.example .env

# 3. Схема БД
go run ./cmd/migrate

# 4. Первый администратор
go run ./cmd/create-admin -email admin@example.com -password 'change-me-please' -last-name 'Администратор' -first-name 'Системный'

# 5. API
go run ./cmd/api
```

Проверка:

```bash
curl http://localhost:8080/health
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

## Переменные окружения

| Переменная | Обязательна | По умолчанию | Назначение |
| --- | --- | --- | --- |
| `DATABASE_URL` | да | — | DSN PostgreSQL |
| `JWT_SECRET` | да | — | секрет подписи JWT |
| `HTTP_ADDR` | нет | `:8080` | адрес сервера |
| `APP_ENV` | нет | `development` | окружение |
| `LOG_LEVEL` | нет | `info` | `debug/info/warn/error` |
| `CORS_ORIGINS` | нет | локальные адреса + Capacitor | список Origin через запятую |
| `PUBLIC_BASE_URL` | нет | `http://localhost:5173` | база для публичных ссылок |
| `JWT_ACCESS_TTL` | нет | `15m` | время жизни access-токена |
| `JWT_REFRESH_TTL` | нет | `720h` | время жизни refresh-токена |
| `PASSWORD_RESET_TTL` | нет | `1h` | время жизни токена сброса пароля |
| `TOKEN_CLEANUP_INTERVAL` | нет | `1h` | период очистки истёкших токенов; `0` отключает |
| `UPLOAD_ORDERS_URL` | нет | `http://localhost:8282/uploadOrders` | URL источника заказов |
| `UPLOAD_INTERVAL` | нет | `30s` | период опроса источника заказов |
| `DB_MAX_OPEN_CONNS` | нет | `25` | размер пула |
| `DB_MAX_IDLE_CONNS` | нет | `5` | idle-соединения |

## API

Контракт: [../docs/api.md](../docs/api.md).

Сейчас работают `GET /health`, `GET /healthz`, `GET /readyz`, auth-сценарии
(`register`/`login`/`refresh`/`logout`/`me`/`change-password`/password-reset),
управление пользователями (`GET/POST/PATCH /users`, `PUT /users/:id/competencies`),
каталог (`GET/POST/PATCH /services`, `GET /services/:id`) и заказы:
`GET/POST /orders`, `GET/PATCH /orders/:id`, `claim`, `take`, `assign`,
`complete`, `cancel`, `confirm-payment`, `GET /public/orders/:token`.
Остальные бизнес-эндпоинты (уведомления, онлайн-оплата) зарегистрированы,
закрыты auth/ролевыми middleware и возвращают `501 not_implemented`.

Доменная модель и обоснования решений: [../docs/analysis.md](../docs/analysis.md).

## Авторизация

Защищённые маршруты ожидают `Authorization: Bearer <access_token>`.

- JWT HS256, issuer `officecom`, audience `officecom-api`; claims: `uid`,
  `role`, `email`, `exp` (15 минут по умолчанию).
- `middleware.Auth` проверяет подпись, срок действия, issuer/audience и роль.
- Ролевые guard'ы: `RequireClient`, `RequireEngineer`, `RequireManager`,
  `RequireAdmin`, а также `RequireRole(...)` для комбинаций.
- `RequireManager` пропускает и менеджера, и администратора: администратор —
  суперпользователь.
- Публичные маршруты: `/health`, `/healthz`, `/readyz`, `/auth/register`, `/auth/login`,
  `/auth/refresh`, `/auth/password-reset/request`, `/auth/reset-password`,
  `/api/v1/public/orders/:token`.
- Без токена — `401`, при недостаточной роли — `403`.

Реализовано:

- регистрация клиента (bcrypt, только роль `client`);
- создание клиентов, менеджеров и инженеров менеджером или администратором
  (`POST /users`, без публичной регистрации сотрудников); роль `admin` через API
  не выдаётся;
- список пользователей (`GET /users`): менеджер видит клиентов, менеджеров и
  инженеров (кроме администраторов), администратор — всех; фильтры по роли,
  активности, поиску и услуге;
- изменение сотрудника (`PATCH /users/:id`): имя, контакты, роль, активность;
  администраторов менять нельзя, при деактивации/смене роли отзываются сессии;
- компетенции инженера (`PUT /users/:id/competencies`): полная замена набора
  услуг, только для роли `engineer`; пустой список очищает набор;
- вход и выдача access + refresh;
- refresh с ротацией refresh-токена;
- logout с отзывом токена;
- `me`;
- смена пароля с отзывом всех refresh-сессий;
- запрос и подтверждение сброса пароля (одноразовый `PasswordResetToken`).
- В development запрос сброса возвращает `reset_token` для проверки; в
  production токен должен уходить письмом — почтовая доставка пока не подключена.

Первый администратор создаётся CLI:

```bash
go run ./cmd/create-admin \
  -email admin@example.com \
  -password 'change-me-please' \
  -last-name 'Администратор' \
  -first-name 'Системный'
```

- без `-force` команда откажется работать, если администратор уже есть;
- `-force` позволяет создать ещё одного администратора;
- пароль можно не передавать в аргументах, а задать `ADMIN_PASSWORD`;
- ФИО задаётся `-last-name`, `-first-name`, `-middle-name` или
  `ADMIN_LAST_NAME`, `ADMIN_FIRST_NAME`, `ADMIN_MIDDLE_NAME`;
- после создания администратор входит через `/auth/login` и создаёт клиентов,
  менеджеров и инженеров через `POST /users`; менеджеры тоже могут создавать
  эти роли.

## Очистка токенов

При старте API запускается фоновая очистка:

- истёкшие `refresh_tokens`;
- истёкшие `password_reset_tokens`.

Она выполняется сразу при старте и затем раз в `TOKEN_CLEANUP_INTERVAL`
(по умолчанию `1h`). `0` отключает очистку. Логи — `expired tokens cleaned`.

## Жизненный цикл заказа

Вместо одного `PATCH /orders/:id/status` — отдельное действие на каждый шаг:

| Шаг | Эндпоинт | Роль |
| --- | --- | --- |
| Создать | `POST /api/v1/orders` | клиент, менеджер, администратор |
| Взять на оформление | `POST /api/v1/orders/:id/claim` | менеджер, администратор |
| Взять в работу | `POST /api/v1/orders/:id/take` | инженер, администратор |
| Назначить инженера | `POST /api/v1/orders/:id/assign` | менеджер, администратор |
| Завершить | `POST /api/v1/orders/:id/complete` | инженер, менеджер, администратор |
| Сменить статус | `POST /api/v1/orders/:id/status` | менеджер, администратор |
| Отметить услугу выполненной | `POST /api/v1/orders/:id/items/:item_id/complete` | инженер, менеджер, администратор |
| Отменить | `POST /api/v1/orders/:id/cancel` | клиент, менеджер, администратор |
| Подтвердить оплату | `POST /api/v1/orders/:id/confirm-payment` | менеджер, администратор |
| Онлайн-оплата | `POST /api/v1/orders/:id/payment` | клиент |

Обработчики всех шагов, кроме `PayOrder`, подключены к `OrderService`:
список, создание, карточка, `claim`, `take`, `assign`, `complete`,
`complete item`, `cancel`, `confirm-payment` и публичная карточка. `PayOrder` остаётся `501` до выбора
платёжного провайдера. `PATCH /orders/:id` позволяет менеджеру/администратору
заменить состав корзины (`items[]`) и изменить служебные поля; статус меняется
только отдельными действиями. Инженер может менять только комментарий.

## Уведомления

Защищённые роуты для текущего пользователя:

| Метод | Путь | Назначение |
| --- | --- | --- |
| GET | `/api/v1/notifications` | список с пагинацией |
| GET | `/api/v1/notifications/unread-count` | количество непрочитанных |
| PATCH | `/api/v1/notifications/:id/read` | отметить прочитанным |
| POST | `/api/v1/notifications/read-all` | отметить все |

Уведомления создаются системой при событиях заказа/оплаты; пользователь видит
только свои. Обработчики пока `501`; каналы `email`/`sms`/`telegram` описаны в
модели, но внешняя доставка появится отдельным этапом.

## Схема БД

`go run ./cmd/migrate` сначала создаёт базовую схему через GORM AutoMigrate,
затем применяет версионированные SQL-миграции из
`internal/database/migrations/*.sql`. Применённые версии фиксируются в таблице
`schema_migrations`.

Миграции встроены в бинарник через `go:embed`, поэтому Docker-образ не требует
отдельного копирования SQL-файлов. В compose команда запуска:

```text
/app/migrate && /app/api
```

то есть миграции применяются до старта API.

Индексы заказов (`0001_order_indexes.sql`):

- `status + created_at DESC` — фильтр по статусу и сортировка;
- `created_at DESC` — сортировка списка;
- `number`, `external_id` — поиск по номеру/внешнему ID;
- `client_id`, `manager_id`, `engineer_id`;
- `payment_status`, `is_asap`, `contact_phone`.

Таблицы:

- `users` — клиенты, инженеры, менеджеры, администраторы;
- `engineer_competencies` — many-to-many компетенций;
- `services` — каталог услуг; произвольные опции услуги хранятся в
  `services.options` (JSONB), отдельной таблицы моделей нет;
- `orders` — шапка заказа-корзины: клиент, инженер, получение, оплата, статус;
- `order_items` — позиции корзины: услуга, снимок названия и технической ссылки,
  выбранные опции (`order_items.options` — JSONB), количество, `unit_price`,
  `total_price`, позиция, `work_done` и `completed_at`;
- `order_equipments` — оборудование клиента: название, модель, штрихкод,
  серийный номер, комментарий; каждая запись — одна единица;
- `order_status_histories` — таймлайн статусов;
- `notifications` — уведомления пользователям: тип события, канал, статус
  доставки, JSONB-payload, `read_at`/`sent_at`;
- `refresh_tokens` — серверные сессии;
- `password_reset_tokens` — одноразовые токены сброса пароля (хеш, срок,
  `used_at`).

Опция услуги описывается объектом `{key, label, type, required, choices[]}`;
`type` — `select`, `text`, `number`, `boolean`, у `select` есть варианты с
необязательной надбавкой `price_delta` в рублях. Модель картриджа — лишь один
из примеров опции.

Деньги хранятся в рублях с копейками (`numeric(12,2)`). Цена позиции:
`unit_price = base_price + Σ price_delta`, `total_price = unit_price × quantity`;
итог заказа — сумма позиций. Публичная ссылка — `orders.public_token`
(32 случайных байта, base64url), не перебирается и не совпадает с `id`.

AutoMigrate используется только для базовой схемы. SQL-миграции применяются
транзакционно и не повторяются после записи версии в `schema_migrations`.

## Docker

Из корня репозитория:

```bash
docker compose up -d --build
```

Контейнер `api` сам применяет миграции и запускается на `:8080`.
Для локальной разработки удобнее держать в Docker только `db`, а API запускать
через `go run`.

Первый администратор через Docker:

```bash
docker compose run --rm --entrypoint /app/create-admin api \
  -email admin@example.com -password 'change-me-please' \
  -last-name 'Администратор' -first-name 'Системный'
```

## Команды

```bash
go run ./cmd/api           # API
go run ./cmd/migrate       # миграции
go run ./cmd/create-admin  # первый администратор
go test ./...              # тесты
go vet ./...               # статический анализ
gofmt -l -w .              # форматирование
```

## Следующие шаги

1. Уведомления: обработчики и генерация при событиях заказа.
2. Онлайн-оплата и вебхуки.
3. Управление сотрудниками: приглашения, верификация email, доставка писем.
4. Интеграционные тесты на PostgreSQL.
