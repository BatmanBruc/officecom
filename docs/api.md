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
| GET | `/users?role=&is_active=&search=&task_type_id=&page=&limit=` | менеджер, администратор |
| POST | `/users` | менеджер, администратор |
| PATCH | `/users/{id}` | администратор |
| PUT | `/users/{id}/competencies` | менеджер, администратор |

`GET /users` возвращает `{ items, total, page, limit }`. Администратор видит всех,
менеджер — клиентов, менеджеров и инженеров, но не администраторов. Фильтры: роль,
активность, поиск по имени/email/телефону, тип задачи компетенции, пагинация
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

`PUT /users/{id}/competencies` — полная замена набора типов задач инженера:

```json
{ "task_type_ids": ["uuid", "uuid"] }
```

Доступ — менеджер или администратор. Компетенции задаются только пользователю с
ролью `engineer`; пустой массив очищает набор. Неизвестный тип задачи — `422`.
Ответ — `200` + `User` с актуальными `competencies`. Компетенция — это связь
«инженер ↔ тип задачи», без уровней и отдельных сертификатов.

## Заказы

| Метод | Путь | Доступ | Назначение |
| --- | --- | --- | --- |
| GET | `/orders?status=&service_id=&engineer_id=&client_id=&is_asap=&page=&limit=` | авторизован, с ролевой фильтрацией | список |
| POST | `/orders` | клиент, менеджер, администратор | создать |
| GET | `/orders/{id}` | клиент-владелец, инженер заказа, менеджер, администратор | карточка |
| PATCH | `/orders/{id}` | менеджер, администратор | изменить |
| POST | `/orders/{id}/claim` | менеджер, администратор | взять заказ на оформление |
| POST | `/orders/{id}/assign` | менеджер, администратор | назначить ответственного инженера и все задачи заказа |
| POST | `/orders/{id}/status` | менеджер, администратор | вручную сменить статус |
| POST | `/orders/{id}/items/{item_id}/complete` | менеджер, администратор | отметить услугу выполненной |
| POST | `/orders/{id}/confirm-payment` | менеджер, администратор | подтвердить наличные |
| DELETE | `/orders/{id}` | администратор | удалить неоплаченный заказ |

`GET /orders` возвращает `{ items, total, page, limit }`. Клиент видит свои
заказы, инженер — назначенные, менеджер и администратор — все; менеджер и
администратор могут фильтровать по `client_id` и `engineer_id`. Параметр
`search` ищет по внешнему ID, номеру заказа, мастеру, UUID заказа, контактному
лицу/телефону, ФИО и контактам клиента, а также по названию/модели/серийному
номеру/штрихкоду оборудования. `date_from` и `date_to` фильтруют по дате создания в формате
`YYYY-MM-DD`.

`PATCH /orders/{id}` меняет служебные поля: `client_id`, `contact_name`,
`contact_phone`, `fulfillment_type`, `address`, `comment`, `is_asap`, `due_date`
(`clear_due_date` очищает дату), а также состав
заказа — `items[]` (полная замена, только менеджер/администратор), а также
`equipment[]` — оборудование клиента (полная замена). Состав
пересчитывается на сервере, проверяются опции, активность услуг и компетенции
назначенного инженера. `status` через PATCH запрещён — только отдельными
действиями. Инженер заказ не изменяет: карточка заказа доступна ему только для
просмотра, задачи он берёт из списка задач (`POST /tasks/{id}/claim`).

`POST /orders/{id}/assign` назначает инженера ответственным за заказ и тем же
инженером заполняет исполнителей всех задач заказа. При создании заказа
`engineer_id` в теле `POST /orders` назначается задачам, у которых исполнитель
не указан; отдельной задаче можно сразу передать своего `engineer_id`.

Удалить заказ может только администратор и только неоплаченный: удаление
необратимо вместе с задачами, товарами, возвратами и историей.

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
  "payment_method": "cash"         // онлайн-оплата не используется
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
  "payment_method": "cash",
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

В заказах, созданных через задачи, `items` может быть пустым, а состав
описывается в `tasks` (задачи с оборудованием, услугами, товарами и статусом).

Сервер валидирует значения по `services.options`, сохраняет снимок опций в
`order_items.options` и считает:

- `unit_price = base_price + Σ price_delta выбранных опций`;
- `total_price позиции = unit_price × quantity`;
- `total_price заказа = Σ total_price позиций`.


Действия по жизненному циклу — отдельные эндпоинты, а не произвольная смена
статуса:

```json
// POST /orders/{id}/claim — без тела
// POST /orders/{id}/assign
{ "engineer_id": "uuid" }

// POST /orders/{id}/status
{ "status": "formed", "comment": "Заказ оформлен" }

// POST /orders/{id}/items/{item_id}/complete
{ "work_done": "Заменил картридж и проверил тестовую печать" }
```

`claim` — менеджер берёт клиентский заказ на оформление:

- `manager_id` становится текущим менеджером;
- статус остаётся `new`;
- ответ — полная карточка заказа, чтобы открыть страницу оформления;
- повторный вызов тем же менеджером идемпотентен;
- если заказ уже взял другой менеджер или он вышел из `new` — `409`.

Статусы заказа:

- `new` — «Новый»: заказ создан клиентом или является черновиком менеджера;
- `formed` — «Оформленный»: заказ оформлен, инженер может брать задачи в работу;
- `ready` — «Готов»: все задачи выполнены или закрыты возвратом;
- `completed` — «Завершён»: оплата подтверждена.

Переходы:

- `assign` только назначает инженера и не меняет статус;
- `status`: менеджер может перевести `new → formed`; `formed → ready`
  разрешён только когда все задачи выполнены или возвращены; `ready → formed`
  используется при появлении незавершённой задачи; статус `completed`
  выставляется только подтверждением оплаты;
- `confirm-payment`: `payment_status: unpaid → paid` и статус заказа
  `ready → completed`;
- онлайн-оплата не используется: `payment_method` всегда `cash`, эндпоинт
  `POST /orders/{id}/payment` удалён;
- эндпоинты `take`, `complete` и `cancel` уровня заказа удалены: работа ведётся
  задачами, отмена/возврат — через статусы задач.

Сервер проверяет компетенцию инженера, допустимость перехода и права на заказ,
затем фиксирует изменение в `order_status_histories` одной транзакцией.
`GET /orders`, `POST /orders`, `GET/PATCH /orders/{id}`, `claim`, `assign`,
`status`, `complete items`, `confirm-payment` и публичная карточка
подключены к `OrderService`.

При импорте из внешней системы исходный числовой код статуса сохраняется в
`external_status_code`, а рабочий статус заказа получается из него по
соответствию: `1 → new`, `3/4/8/9 → formed`, `7 → ready`, `5/6 → completed`.

## Задачи

| Метод | Путь | Доступ |
| --- | --- | --- |
| GET | `/tasks?order_id=&engineer_id=&status=&search=&has_equipment=&page=&limit=` | менеджер, администратор; инженер — только назначенные ему |
| POST | `/orders/{order_id}/tasks` | менеджер, администратор |
| GET | `/tasks/{id}` | менеджер, администратор; назначенный инженер |
| PATCH | `/tasks/{id}` | менеджер, администратор; инженер — статусы `in_progress`/`postponed`/`done` |
| PATCH | `/tasks/{id}/composition` | менеджер, администратор; назначенный инженер |
| PATCH | `/tasks/{id}/service` | менеджер, администратор; назначенный инженер |
| POST | `/tasks/{id}/claim` | инженер | взять свободную задачу из списка задач |
| POST | `/tasks/{id}/scan` | инженер, менеджер, администратор | обработать штрихкод в задаче |
| GET | `/tasks/{id}/history` | менеджер, администратор |
| GET | `/tasks/{id}/status-history` | менеджер, администратор |
| GET | `/tasks/{id}/events` | инженер, менеджер, администратор |
| DELETE | `/tasks/{id}` | менеджер, администратор |

Задачу в карточке заказа инженер не берёт: для этого используется только
собственный список задач. Удалить задачу может менеджер или администратор;
задачу завершённого заказа и импортированную задачу удалить нельзя.

`POST /tasks/{id}/scan` принимает `{ "barcode": "..." }` и обрабатывает
штрихкод в контексте задачи:

- штрихкод картриджа (штрихкод связи клиента или штрихкод оборудования)
  переводит задачу в `in_progress`, а повторный скан — в `done`;
- штрихкод тонера переключает услугу на «Заправка картриджа» и запускает
  таймер заправки, повторный скан останавливает таймер;
- штрихкод комплектующей добавляет товар в задачу, повторный скан удаляет его;
- завершить задачу во время активной заправки нельзя.

При завершении задачи поле `work_done` заполняется автоматически из услуг и
установленных комплектующих, например: «Заправка картриджа, установка чипа».

Ответ содержит `{ task, action, message }`. В задаче сохраняются таймеры
`work_started_at`, `refill_started_at`, `refill_finished_at`.

Статусы задачи:

`created` (Создан), `postponed` (Отложен), `returned` (Возвращен),
`in_progress` (В работе), `done` (Выполнено), `refused` (Отказ).

Переходы:

- `created → postponed` — нужна причина в `postpone_reason`;
- `created → in_progress` — только при назначенном инженере и статусе заказа `formed`;
- `postponed → in_progress`;
- `in_progress → postponed` — с причиной;
- `in_progress → done` — нужен `work_done`;
- `done → returned` — оформление возврата: причина, `refund_amount`,
  `refund_final` (менеджер/администратор). При `refund_final = true` задача
  получает статус `refused`, иначе — `returned`. Возврат доступен только для
  оплаченного и завершённого заказа;
- `returned → in_progress` — возврат в работу неокончательного возврата;
- `refused` — окончательный статус, выставляется только через окончательный
  возврат.

Пример изменения статуса задачи:

```json
// PATCH /tasks/{id}
{ "status": "postponed", "postpone_reason": "Ожидаем запчасть" }

// PATCH /tasks/{id}
{ "status": "done", "work_done": "Заменил картридж, проверил печать" }

// PATCH /tasks/{id}
{
  "status": "returned",
  "return_reason": "Возврат согласован",
  "refund_amount": 1500,
  "refund_final": true
}
```

После изменения задачи сервер автоматически пересматривает статус заказа:
`formed → ready`, когда все задачи выполнены или возвращены, и `ready → formed`,
если появилась незавершённая задача. Инженеру цены услуг и товаров в ответах
`/tasks` не отдаются.

## Возвраты

Возврат — отдельная сущность `order_returns`:
`id`, `order_id`, `target_type` (`task` / `product`), `task_id`,
`order_product_id`, `reason`, `final`, `amount`, `created_by_id`, `created_at`.

Сумма из заказа вычитается **только при `final = true`**. Неокончательный
возврат товара позволяет заменить его без изменения итога заказа.
Оформление и изменение возвратов доступны только для оплаченного и
завершённого заказа (`payment_status = paid`, `status = completed`).

| Метод | Путь | Доступ | Назначение |
| --- | --- | --- | --- |
| POST | `/orders/{order_id}/returns` | менеджер, администратор | возврат товара |
| PATCH | `/orders/{order_id}/returns/{return_id}` | менеджер, администратор | изменить `reason`, `amount`, `final` |

Возврат задачи оформляется через `PATCH /tasks/{id}`: передаются
`status: returned`, `return_reason`, `refund_amount`, `refund_final`.
При `refund_final = false` задача получает статус `returned`, при
`refund_final = true` — `refused`. Данные сохраняются в `order_returns`.
Возвраты также возвращаются в карточке заказа в поле `returns`.

## Публичный доступ по ссылке

| Метод | Путь | Доступ |
| --- | --- | --- |
| GET | `/public/orders/{token}` | без авторизации |

Возвращает ограниченное представление: состав заказа (`items` с названиями услуг,
опциями, количеством и суммой), задачи (`tasks` с типом, статусом, названиями
услуг и оборудования и суммой), статус, телефон менеджера, способ получения,
адрес (только для доставки), дата/время, цена, статус оплаты, таймлайн статусов.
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
- **Статус реализации:** HTTP-обработчики уведомлений пока возвращают
  `501 not_implemented`; модель и маршруты подготовлены.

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
