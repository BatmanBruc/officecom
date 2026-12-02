# OfficeCom Manager — контракт API v1

Базовый префикс: `/api/v1`. Формат — JSON (`application/json`).
Деньги передаются в рублях с копейками (`numeric(12,2)`), валюта — `RUB`.

## Формат ошибок

```json
{
  "error": {
    "code": "validation_error",
    "message": "Поле email обязательно",
    "details": { "email": "required" }
  },
  "request_id": "c0a8012e-..."
}
```

Коды: `validation_error` (422), `unauthorized` (401), `forbidden` (403),
`not_found` (404), `conflict` (409), `not_implemented` (501), `internal_error` (500).

## Роли

`client` (клиент), `engineer` (инженер), `manager` (менеджер), `admin`
(администратор). Публичная регистрация создаёт только `client`; клиентов,
менеджеров и инженеров могут создавать менеджер и администратор через
`POST /users`. Администратор имеет полный доступ и управляет ролями.

Защищённые эндпоинты требуют `Authorization: Bearer <access_token>`. Без
токена возвращается `401`, при недостаточной роли — `403`. Публичные маршруты:
`/auth/register`, `/auth/login`, `/auth/refresh`, `/auth/password-reset/request`,
`/auth/reset-password`, `/public/orders/{token}`.

## Авторизация

`Authorization: Bearer <access_token>`.

| Метод | Путь | Тело | Ответ |
| --- | --- | --- | --- |
| POST | `/auth/register` | `{ last_name, first_name, middle_name, email, phone, password }` | `201` + `AuthSession` |
| POST | `/auth/login` | `{ email, password }` | `200` + `AuthSession` |
| POST | `/auth/refresh` | `{ refresh_token }` | `200` + `AuthSession` |
| POST | `/auth/logout` | `{ refresh_token }` | `204` |
| GET | `/auth/me` | — | `200` + `User` |
| POST | `/auth/change-password` | `{ current_password, new_password }` | `204` |
| POST | `/auth/password-reset/request` | `{ email }` | `202` |
| POST | `/auth/reset-password` | `{ token, new_password }` | `204` |
| POST | `/auth/password-reset/confirm` | `{ token, new_password }` | `204` (алиас) |

```json
// AuthSession
{
  "access_token": "eyJ...",
  "refresh_token": "opaque-token",
  "expires_in": 900,
  "user": {
    "id": "uuid",
    "role": "client",
    "last_name": "Петров",
    "first_name": "Иван",
    "middle_name": "Сергеевич",
    "email": "ivan@example.com",
    "phone": "+7 999 000-00-00",
    "is_active": true,
    "created_at": "2026-01-01T00:00:00Z"
  }
}
```

- `refresh` ротирует refresh-токен: старый отзывается, выдаётся новый.
- `change-password` требует текущий пароль и отзывает все refresh-сессии.
- `password-reset/request` не раскрывает существование аккаунта. В production
  токен должен уходить письмом; до подключения почты в development в ответе
  возвращается `reset_token` для проверки сценария.
- `password-reset/confirm` принимает одноразовый токен, меняет пароль, отзывает
  сессии. Повторное использование токена отклоняется. Канонический путь —
  `/auth/reset-password`; `/auth/password-reset/confirm` оставлен алиасом.
- Пароль: 8–72 символа, хранится bcrypt-хешем.

## Каталог услуг

| Метод | Путь | Доступ | Назначение |
| --- | --- | --- | --- |
| GET | `/services?search=&include_inactive=&page=&limit=` | авторизован | услуги с опциями |
| GET | `/services/{id}` | авторизован | услуга |
| POST | `/services` | менеджер, администратор | создать услугу |
| PATCH | `/services/{id}` | менеджер, администратор | изменить услугу и её опции |

`GET /services` по умолчанию возвращает только активные услуги. Менеджер и
администратор могут передать `include_inactive=true`. Ответ — массив `Service`;
`page`/`limit` ограничивают выборку. Неактивную услугу по `GET /services/{id}`
видят только менеджер и администратор; остальным возвращается `404`.

Создание:

```json
{
  "slug": "cartridge-refill",
  "name": "Заправка картриджа",
  "description": "Лазерные картриджи HP, Canon, Samsung",
  "technical_doc_url": "https://docs.example.com/cartridge",
  "base_price": 999900,
  "currency": "RUB",
  "is_active": true,
  "sort_order": 10,
  "options": [
    {
      "key": "model",
      "label": "Модель",
      "type": "select",
      "required": true,
      "choices": [
        { "value": "hp-ce285a", "label": "HP CE285A", "price_delta": 0 },
        { "value": "canon-725", "label": "Canon 725", "price_delta": 15000 }
      ]
    },
    {
      "key": "comment",
      "label": "Комментарий",
      "type": "text",
      "required": false,
      "placeholder": "Уточните детали"
    }
  ]
}
```

`PATCH /services/{id}` принимает те же поля частично; `options` заменяет схему
опций целиком. `slug` — строчные латинские буквы, цифры и дефис. `base_price` —
в рублях, не может быть отрицательной. Удаления нет: услуга деактивируется
через `"is_active": false`.

```json
// Service
{
  "id": "uuid",
  "slug": "cartridge-refill",
  "name": "Заправка картриджа",
  "description": "Лазерные картриджи HP, Canon, Samsung",
  "technical_doc_url": "https://docs.example.com/cartridge",
  "base_price": 999900,
  "currency": "RUB",
  "is_active": true,
  "sort_order": 10,
  "options": [
    {
      "key": "model",
      "label": "Модель",
      "type": "select",
      "required": true,
      "choices": [
        { "value": "hp-ce285a", "label": "HP CE285A", "price_delta": 0 },
        { "value": "canon-725", "label": "Canon 725", "price_delta": 15000 }
      ]
    },
    {
      "key": "comment",
      "label": "Комментарий",
      "type": "text",
      "required": false,
      "placeholder": "Уточните детали"
    }
  ]
}
```

`options` — JSONB-массив произвольных опций услуги. Поддерживаемые `type`:
`select`, `text`, `number`, `boolean`. Для `select` обязательны `choices`;
`price_delta` — надбавка к базовой цене в рублях. Модель — лишь один из
примеров опции, количество опций не ограничено.

## Пользователи и компетенции

| Метод | Путь | Доступ |
| --- | --- | --- |
| GET | `/users?role=&is_active=&search=&service_id=&page=&limit=` | менеджер, администратор |
| POST | `/users` | менеджер, администратор |
| PATCH | `/users/{id}` | администратор |
| PUT | `/users/{id}/competencies` | менеджер, администратор |

`GET /users` возвращает `{ items, total, page, limit }`. Администратор видит всех,
менеджер — клиентов, менеджеров и инженеров, но не администраторов. Фильтры: роль,
активность, поиск по имени/email/телефону, услуга компетенции, пагинация
(`page` с 1, `limit` 1–100).

`POST /users` — создание пользователя менеджером или администратором:

```json
{
  "last_name": "Ковалёв",
  "first_name": "Павел",
  "middle_name": "Сергеевич",
  "email": "engineer@example.com",
  "phone": "+7 999 111-22-33",
  "password": "initial-password",
  "role": "engineer" // client | manager | engineer
}
```

Ответ — `201` + `User`. Публичная регистрация (`/auth/register`) всегда создаёт
только `client`. Пароль задаёт создатель, пользователь может сменить его после
входа. Роль `admin` через этот endpoint не выдаётся — администраторы создаются
CLI `cmd/create-admin` при развёртывании.

`PATCH /users/{id}` — частичное изменение:

```json
{
  "last_name": "Ковалёв",
  "first_name": "Павел",
  "middle_name": "Сергеевич",
  "email": "lead-engineer@example.com",
  "phone": "+7 999 111-22-33",
  "role": "manager",
  "is_active": false
}
```

Все поля опциональны. Администратора изменить нельзя; роль клиента через этот
endpoint не меняется; роль сотрудника — только `manager`/`engineer`. При
деактивации или смене роли отзываются refresh-сессии и reset-токены
пользователя. Ответ — `200` + обновлённый `User`.

`PUT /users/{id}/competencies` — полная замена набора услуг инженера:

```json
{ "service_ids": ["uuid", "uuid"] }
```

Доступ — менеджер или администратор. Компетенции задаются только пользователю с
ролью `engineer`; пустой массив очищает набор. Неизвестная услуга — `422`.
Ответ — `200` + `User` с актуальными `competencies`. Компетенция — это связь
«инженер ↔ услуга», без уровней и отдельных сертификатов.

## Заказы

| Метод | Путь | Доступ | Назначение |
| --- | --- | --- | --- |
| GET | `/orders?status=&service_id=&engineer_id=&client_id=&is_asap=&page=&limit=` | авторизован, с ролевой фильтрацией | список |
| POST | `/orders` | клиент, менеджер, администратор | создать |
| GET | `/orders/{id}` | клиент-владелец, инженер заказа, менеджер, администратор | карточка |
| PATCH | `/orders/{id}` | менеджер, администратор; инженер — только служебные поля | изменить |
| POST | `/orders/{id}/take` | инженер, администратор | взять в работу |
| POST | `/orders/{id}/claim` | менеджер, администратор | взять заказ на оформление |
| POST | `/orders/{id}/assign` | менеджер, администратор | назначить инженера |
| POST | `/orders/{id}/complete` | инженер, менеджер, администратор | завершить заказ |
| POST | `/orders/{id}/status` | менеджер, администратор | вручную сменить статус |
| POST | `/orders/{id}/items/{item_id}/complete` | инженер, менеджер, администратор | отметить услугу выполненной |
| POST | `/orders/{id}/cancel` | клиент, менеджер, администратор | отменить заказ |
| POST | `/orders/{id}/confirm-payment` | менеджер, администратор | подтвердить наличные |
| POST | `/orders/{id}/payment` | клиент | инициировать онлайн-оплату (пока `501`) |

`GET /orders` возвращает `{ items, total, page, limit }`. Клиент видит свои
заказы, инженер — назначенные, менеджер и администратор — все; менеджер и
администратор могут фильтровать по `client_id` и `engineer_id`. Параметр
`search` ищет по внешнему ID, номеру заказа, мастеру, UUID заказа, контактному
лицу/телефону, ФИО и контактам клиента, а также по названию/модели/серийному
номеру/штрихкоду оборудования. `date_from` и `date_to` фильтруют по дате создания в формате
`YYYY-MM-DD`.

`PATCH /orders/{id}` меняет служебные поля: `contact_name`, `contact_phone`,
`fulfillment_type`, `address`, `comment`, `is_asap`, `due_date`, а также состав
заказа — `items[]` (полная замена, только менеджер/администратор), а также
`equipment[]` — оборудование клиента (полная замена). Состав
пересчитывается на сервере, проверяются опции, активность услуг и компетенции
назначенного инженера. `status` через PATCH запрещён — только отдельными
действиями. Инженер может менять только `comment`.

Создание:

```json
{
  "items": [
    {
      "service_id": "uuid",
      "options": { "model": "hp-ce285a", "comment": "Нужно срочно" },
      "quantity": 1
    },
    {
      "service_id": "uuid-2",
      "options": { "model": "canon-725" },
      "quantity": 2
    }
  ],
  "equipment": [
    {
      "name": "Принтер HP LaserJet",
      "model": "LaserJet Pro M404dn",
      "barcode": "4601234567890",
      "serial_number": "S/N 123456",
      "comment": "Замят лист, требуется чистка"
    }
  ],
  "client_id": "uuid",            // только менеджер/администратор
  "engineer_id": "uuid",          // только менеджер/администратор, опционально
  "contact_name": "Иван",
  "contact_phone": "+7 999 000-00-00",
  "fulfillment_type": "pickup",    // pickup | remote | delivery
  "address": "",                   // обязателен для delivery
  "comment": "Нужно срочно",
  "is_asap": true,
  "due_date": "2026-01-02T10:00:00Z",
  "payment_method": "online"       // cash | online
}
```

Ответ заказа:

```json
{
  "id": "uuid",
  "external_id": "0000271-20220810",
  "number": "0000271",
  "master": "master",
  "public_token": "FPq...",
  "public_url": "https://app.example.com/order/FPq...",
  "status": "new",
  "items": [
    {
      "id": "uuid",
      "service_id": "uuid",
      "service": { "id": "uuid", "name": "Заправка картриджа", "technical_doc_url": "https://..." },
      "service_name": "Заправка картриджа",
      "technical_doc_url": "https://...",
      "options": [
        {
          "key": "model",
          "label": "Модель",
          "value": "hp-ce285a",
          "value_label": "HP CE285A",
          "price_delta": 0
        }
      ],
      "quantity": 1,
      "unit_price": 999900,
      "total_price": 999900,
      "work_done": "",
      "completed_at": null,
      "position": 0
    }
  ],
  "equipment": [
    {
      "id": "uuid",
      "name": "Принтер HP LaserJet",
      "model": "LaserJet Pro M404dn",
      "barcode": "4601234567890",
      "serial_number": "S/N 123456",
      "comment": "Замят лист, требуется чистка",
      "created_at": "2026-01-01T10:00:00Z",
      "updated_at": "2026-01-01T10:00:00Z"
    }
  ],
  "client": { "id": "uuid", "last_name": "Петров", "first_name": "Иван", "middle_name": "Сергеевич", "phone": "+7 999..." },
  "engineer": null,
  "manager": { "id": "uuid", "last_name": "Иванова", "first_name": "Ольга", "middle_name": "" },
  "contact_name": "Иван",
  "contact_phone": "+7 999 000-00-00",
  "fulfillment_type": "pickup",
  "address": "",
  "comment": "Нужно срочно",
  "is_asap": true,
  "due_date": "2026-01-02T10:00:00Z",
  "status_history": [
    { "status": "new", "comment": "Заказ создан", "changed_by": "Иван", "created_at": "2026-01-01T10:00:00Z" }
  ],
  "payment_method": "online",
  "payment_status": "unpaid",
  "total_price": 999900,
  "currency": "RUB",
  "paid_at": null,
  "created_at": "2026-01-01T10:00:00Z",
  "updated_at": "2026-01-01T10:00:00Z"
}
```

Заказ — это корзина: `items` содержит минимум одну услугу, у каждой позиции
свои `options`, `quantity`, `unit_price` и `total_price`. `options` передаётся
как объект «ключ опции → значение» (значения — строки; для `boolean` —
`"true"`/`"false"`).

Сервер валидирует значения по `services.options`, сохраняет снимок опций в
`order_items.options` и считает:

- `unit_price = base_price + Σ price_delta выбранных опций`;
- `total_price позиции = unit_price × quantity`;
- `total_price заказа = Σ total_price позиций`.


Действия по жизненному циклу — отдельные эндпоинты, а не произвольная смена
статуса:

```json
// POST /orders/{id}/take — без тела
// POST /orders/{id}/claim — без тела
// POST /orders/{id}/assign
{ "engineer_id": "uuid" }

// POST /orders/{id}/complete
{ "comment": "Работа выполнена" }

// POST /orders/{id}/status
{ "status": "waiting", "comment": "Ожидаем запчасть" }

// POST /orders/{id}/items/{item_id}/complete
{ "work_done": "Заменил картридж и проверил тестовую печать" }

// POST /orders/{id}/cancel
{ "comment": "Клиент передумал" }
```

`claim` — менеджер берёт клиентский заказ на оформление:

- `manager_id` становится текущим менеджером;
- статус остаётся `new`;
- ответ — полная карточка заказа, чтобы открыть страницу оформления;
- повторный вызов тем же менеджером идемпотентен;
- если заказ уже взял другой менеджер или он вышел из `new` — `409`.

Переходы:

- `take`: `new → in_work`;
- `assign` только назначает инженера и не меняет статус;
- `complete`: `in_work → ready`;
- `cancel`: `new | in_work → return_to_client`;
- статусы: `1 new`, `3 ready_for_work`, `4 waiting`, `5 return_to_client`,
  `6 issued`, `7 ready`, `8 return_from_client`, `9 in_work`;
- `confirm-payment`: `payment_status: unpaid → paid`;
- `payment`: пока `501`, провайдер онлайн-оплаты не подключён.

Сервер проверяет компетенцию инженера, допустимость перехода и права на заказ,
затем фиксирует изменение в `order_status_histories` одной транзакцией.
`GET /orders`, `POST /orders`, `GET/PATCH /orders/{id}`, `claim`, `take`, `assign`,
`complete`, `complete items`, `cancel`, `confirm-payment` и публичная карточка
подключены к `OrderService`.

## Публичный доступ по ссылке

| Метод | Путь | Доступ |
| --- | --- | --- |
| GET | `/public/orders/{token}` | без авторизации |

Возвращает ограниченное представление: состав заказа (`items` с названиями услуг,
опциями, количеством и суммой), статус, телефон менеджера, способ получения, адрес
(только для доставки), дата/время, цена, статус оплаты, таймлайн статусов.
Имя инженера, телефон и email клиента не возвращаются.

## Уведомления

| Метод | Путь | Доступ | Назначение |
| --- | --- | --- | --- |
| GET | `/notifications?page=&limit=` | авторизован | уведомления текущего пользователя |
| GET | `/notifications/unread-count` | авторизован | количество непрочитанных |
| PATCH | `/notifications/{id}/read` | автор уведомления | отметить прочитанным |
| POST | `/notifications/read-all` | авторизован | отметить все прочитанными |

```json
// Notification
{
  "id": "uuid",
  "user_id": "uuid",
  "order_id": "uuid",
  "type": "order_status_changed",
  "channel": "in_app",
  "status": "sent",
  "title": "Заказ передан в работу",
  "message": "Инженер Павел взял заказ в работу",
  "payload": { "status": "in_progress" },
  "read_at": null,
  "sent_at": "2026-01-01T10:05:00Z",
  "created_at": "2026-01-01T10:05:00Z"
}
```

- `type`: `order_created`, `order_assigned`, `order_status_changed`,
  `payment_paid` (список расширяется).
- `channel`: `in_app`, `email`, `sms`, `telegram`.
- `status`: `pending`, `sent`, `failed`; прочтение фиксируется отдельно в
  `read_at`.
- Уведомления создаются системой при событиях заказа и оплаты. Пользователь
  видит только свои; обращение к чужому уведомлению — `404`.
- `GET /notifications` — пагинированный ответ `{ items, total, page, limit }`;
  `unread-count` — `{ "count": 3 }`; `read-all` — `204`.
- Доставка во внешние каналы (email/SMS/Telegram) появится отдельным этапом;
  сейчас хранится и отдаётся in-app уведомление.

## Health

| Метод | Путь | Ответ |
| --- | --- | --- |
| GET | `/healthz` | `{ "status": "ok" }` |
| GET | `/readyz` | `200` при доступной БД, иначе `503` |

## Коды и ограничения

- Пагинация: `page` (1..), `limit` (1..100, по умолчанию 20); ответ
  `{ "items": [...], "total": 42, "page": 1, "limit": 20 }`.
- Валидация: email — RFC 5322, телефон — 10–15 цифр, quantity ≥ 1, due_date не в
  прошлом (для клиента), address обязателен при `delivery`.
- Идемпотентность оплаты — по `payment_id` провайдера (поле появится при
  подключении эквайринга).
- Все даты — UTC, ISO 8601.
