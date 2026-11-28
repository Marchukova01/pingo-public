# Pingo REST API — контракт v1
 
**Ответственные:** Mac — оформление контракта и интеграционные проверки; Windows — реализация Go API  
**Область действия:** текущий Go HTTP API Pingo (аккаунты, авторизация и подписки с PostgreSQL).

## 1. Общие правила

- **Базовый адрес в локальной разработке:** `http://localhost:8080`.
- **Маршруты:** `/api/health`, `/api/auth/*`, `/api/users/{id}`, `/api/subscriptions`, `/api/subscriptions/{id}`. Используется префикс `/api`, версии `/v1` в URL нет.
- **Формат ответов:** JSON, заголовок `Content-Type: application/json` (включая ошибки); успешное удаление возвращает `204` без тела.
- **Формат запросов с телом:** JSON, заголовок `Content-Type: application/json`.
- **Имена JSON-полей:** `camelCase`.
- **Идентификатор:** строка, генерируется сервером; клиент не задаёт его при создании.
- **Даты:** строка `YYYY-MM-DD` (например, `2026-11-15`), дата должна существовать.
- **Деньги:** `subCost` — положительное целое число копеек; `userSalary`, если указана, тоже положительное целое число копеек. `30000` означает 300 ₽. Валюта v1 — `RUB`.
- **Хранение:** аккаунты, хеши паролей и подписки сохраняются в PostgreSQL и остаются после перезапуска сервера. Подписки возвращаются в порядке создания.
- **Доступ:** в рабочем сервере `/api/users/{id}` и `/api/subscriptions*` требуют сессионный cookie `pingo_session`. Без него возвращается `401 UNAUTHORIZED`. Пользователь может работать только со своим профилем и подписками; чужой ID возвращает `404 NOT_FOUND`.
- **Сессия:** сервер устанавливает подписанный cookie `pingo_session` на 7 дней с атрибутами `HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/`. Браузер передаёт его автоматически при запросах к тому же сайту. Для удалённого доступа нужен HTTPS; локальный `localhost` поддерживается браузерами для разработки.
- **Окружение:** рабочий сервер читает `DATABASE_URL`, `SESSION_SECRET` и параметры Telegram из закрытого `backend/.env`; образец без секретов — `backend/.env.example`. При запуске миграции применяются автоматически. `GET /api/health` и вход доступны без сессии.

## 2. Модель данных 

Аккаунт создаётся через регистрацию с именем и паролем либо при первом входе через Telegram. Один и тот же аккаунт может иметь оба способа входа. Подписки привязаны к внутреннему `userId`; при создании сервер берёт его из сессии, а не из тела запроса. Настройки уведомлений пока только сохраняются и возвращаются.

### 2.1. Сущность `User`

Профиль пользователя с настройками уведомлений. В текущей реализации эти настройки не связаны с напоминаниями подписки.

| Поле | JSON-тип | Обязательное поле | Комментарий |
|---|---|---|---|
| `id` | `string` | Тех. | Генерируется сервером в формате `user_1`, `user_2` и т. д.; в запросе не задаётся. |
| `userName` | `string` | Да | Пробелы по краям удаляются; после этого имя должно быть непустым и не длиннее 20 символов. |
| `passwordEnabled` | `boolean` | Тех. | `true`, если для аккаунта установлен пароль; само значение пароля и его хеш в ответах не возвращаются. |
| `userCurrency` | `string` | Нет | В v1 поддерживается только `RUB`; при отсутствии поля используется `RUB`. |
| `userSalary` | `integer` или `null` | Нет | Доход в копейках, если пользователь хочет его указать. При отсутствии поля или `null` сохраняется и возвращается `null`. Указанное число должно быть больше `0`, иначе `400 VALIDATION_ERROR`. Сейчас не используется для расчётов. |
| `userNotifications` | `object` | Нет | Поля: `notifsEnableAny` и `notifsEnableDefault` (`boolean`), `notifsDaysInAdvance` (неотрицательное целое число). При отсутствии объекта или отдельных полей используются значения `true`, `true` и `3` соответственно. Пока настройки только сохраняются и возвращаются. |
| `createDate` | `string` | Тех. | Дата создания сущности, заполнятся сервером. |
| `updateDate`| `string` | Тех. | Дата обновления сущности, заполнятся сервером. При создании объекта равна дате создания `createDate`. |

**Объект пользователя:**

```json
{
  "id": "user_1",
  "userName": "Dasha",
  "passwordEnabled": true,
  "userCurrency": "RUB",
  "userSalary": 100000,
  "userNotifications": {
    "notifsEnableAny": true,
    "notifsEnableDefault": true,
    "notifsDaysInAdvance": 2
  },
  "createDate": "2022-11-06",
  "updateDate": "2022-11-06"
}
```

### 2.2. Сущность `Subscription`

Сущность "подписка", содержит основную информацию о подписке.
Все поля, указанные как обязательные, должны быть заполнены ползователем для создания объекта по полученному JSON.
| Поле | JSON-тип | Обязательное поле | Комментарий |
|---|---|---|---|
| `id` | `string` | Тех. | Генерируется сервером в формате `sub_1`, `sub_2` и т. д.; в запросе не задаётся. |
| `userId` | `string` | Тех. | В ответе — внутренний ID владельца. При создании из сессии записывается ID текущего пользователя; переданное клиентом значение переопределяется. При `PATCH` поле менять нельзя. |
| `subName` | `string` | Да | Пробелы по краям удаляются; после этого название должно быть непустым и не длиннее 20 символов. |
| `subDescription` | `string` | Нет | Непустое, без пробелов по краям строки; не более 100 символов. |
| `subCost` | `integer` | Да | Стоимость списания в копейках, > 0. Дробные значения недопустимы. |
| `subCurrency` | `string` | Нет | В v1 поддерживается только `RUB`; при отсутствии поля используется `RUB`. |
| `subPeriod` | `object` | Да | `{ "count": 1, "units": "months" }`: положительное количество и единица `days`, `months` или `years`. |
| `subIsTrial` | `boolean` | Да | Флаг пробной подписки. При `true` поле `subRemainder.remainderOn` по умолчанию тоже `true`; фактическая отправка напоминаний пока не реализована. |
| `subStartDate` | `string` | Да | Корректная календарная дата `YYYY-MM-DD`. |
| `subEndDate` | `string` | Нет | Корректная календарная дата `YYYY-MM-DD`, не раньше `subStartDate`. Если не задана, вычисляется по `subStartDate` и `subPeriod`; конец месяца ограничивается последним днём целевого месяца. `subAutopayment` на расчёт даты не влияет. |
| `subAutopayment` | `boolean` | Нет | Подключен ли автоплатеж. По-умолчанию значение `false`. |
| `subPaymentMethod` | `object` | Нет | Банк и последние четыре цифры карты: {`bankName`:`string`, `cardNumber`:`string`}. `cardNumber` принимает `3242` или `****3242` и возвращается в том же виде; полный номер карты запрещён. |
| `subProductUrl` | `string` | Нет | Ссылка на сайт продукта подписки. |
| `subRemainder` | `object` | Нет | `{ "remainderOn": boolean, "remainderDaysInAdvance": integer }`. Флаг по умолчанию равен `subIsTrial`, число дней по умолчанию — 3; отрицательное значение недопустимо. Настройки пока не запускают отправку напоминаний. |
| `createDate` | `string` | Тех. | Дата создания записи пользователем, заполнятся сервером. |
| `updateDate`| `string` | Тех. | Дата обновления записи пользователем, заполнятся сервером. При создании объекта равна дате создания `createDate`. |

**Объект подписки:**

```json
{
  "id": "sub_1",
  "userId": "user_1",
  "subName": "YandexMusic",
  "subDescription": null,
  "subCost": 30000,
  "subCurrency": "RUB",
  "subPeriod": {
    "count": 1,
    "units": "months"
  },
  "subIsTrial": false,
  "subStartDate": "2022-11-05",
  "subEndDate": "2022-12-05",
  "subAutopayment": false,
  "subPaymentMethod": {
    "bankName": "AlphaBank",
    "cardNumber": "****3242"
  },
  "subProductUrl": null,
  "subRemainder":{
    "remainderOn": true,
    "remainderDaysInAdvance": 3
  },
  "createDate": "2022-11-06",
  "updateDate": "2022-11-06"
}
```

## 3. Эндпоинты

### API-01 · `GET /api/health`

**Назначение:** проверить, принимает ли сервер HTTP-запросы. Тело и параметры не требуются.

**Успех:** HTTP `200 OK`.

```json
{"status":"ok"}
```

**Другие методы:** HTTP `405 Method Not Allowed`, `Allow: GET`.

### API-02 · `GET /api/users/{id}`

**Назначение:** получить свой профиль по идентификатору. Пример: `GET /api/users/user_1`.

**Успех:** HTTP `200 OK`, объект `User`.

**Если ID не найден или принадлежит другому пользователю:** HTTP `404 Not Found`, `NOT_FOUND`.

**Другие методы:** HTTP `405 Method Not Allowed`, `Allow: GET, PATCH, DELETE`.

```json
{
  "error": {
    "code": "NOT_FOUND",
    "message": "User not found"
  }
}
```

### API-03 · `POST /api/auth/password/register`

Создаёт аккаунт Pingo и сразу входит в него. Сессия до регистрации не нужна. Тело — JSON с обязательными `userName` и `password`; необязательные `userCurrency`, `userSalary`, `userNotifications` имеют те же правила и значения по умолчанию, что и у `User`.

```json
{
  "userName": "Dasha",
  "password": "long-password-123",
  "userSalary": 10000000,
  "userNotifications": { "notifsDaysInAdvance": 2 }
}
```

После удаления пробелов по краям имя должно содержать 1–20 символов. Имя для **парольного входа** уникально без учёта регистра среди аккаунтов, у которых установлен пароль; отображаемые имена Telegram-аккаунтов могут совпадать. Пароль — не менее 8 символов Unicode и не более 256 байт. Он сохраняется как хеш Argon2id с индивидуальной случайной солью, а в ответе не возвращается.

**Успех:** `201 Created`, объект `User` с `passwordEnabled: true`, заголовок `Location: /api/users/{id}` и cookie `pingo_session`. Занятое имя — `409 USERNAME_TAKEN`; неверные поля — `400 VALIDATION_ERROR`; некорректный JSON — `400 INVALID_JSON`; неверный `Content-Type` — `415 UNSUPPORTED_MEDIA_TYPE`.

### API-04 · `POST /api/auth/password/login`

Вход по `{"userName":"Dasha","password":"long-password-123"}`. Пробелы по краям имени удаляются, регистр имени не учитывается. **Успех:** `200 OK`, объект `User` и cookie `pingo_session`. Неверное имя или пароль — `401 INVALID_CREDENTIALS` без уточнения, что именно не совпало.

### API-05 · `POST /api/auth/password/setup`

Добавляет пароль **текущему** аккаунту, созданному через Telegram, без создания второго пользователя. Требует сессии; тело — `{"userName":"Dasha","password":"long-password-123"}`. **Успех:** `200 OK`, обновлённый `User` с `passwordEnabled: true`. Если пароль уже установлен — `409 PASSWORD_ALREADY_SET`, если имя занято — `409 USERNAME_TAKEN`. Смена уже установленного пароля этим маршрутом не поддерживается.

### API-06 · `GET /api/auth/telegram/login` и `GET /api/auth/telegram/callback`

`/login` начинает вход: устанавливает краткоживущий cookie состояния и перенаправляет браузер на Telegram (`302 Found`). Telegram возвращает браузер на `/callback` с кодом и состоянием. Сервер обменивает код через настроенный Cloudflare Worker, проверяет подписанный ID-токен и находит или создаёт аккаунт по Telegram ID. Для нового аккаунта `passwordEnabled` равен `false`; пароль можно добавить через `/api/auth/password/setup`. **Успех callback:** cookie `pingo_session` и перенаправление на `/subscriptions` (`302`). При неверном состоянии, коде или токене — перенаправление на `/login?error=telegram_auth_failed`; ошибка сохранения аккаунта даёт `500 INTERNAL_ERROR`. Эти маршруты предназначены для перехода браузера, а не для вызова через JSON API. Адрес callback должен совпадать с Redirect URI в BotFather.

### API-07 · `GET /api/auth/me`

Возвращает `200 OK` и профиль `User` из текущей сессии. Без действительного cookie — `401 UNAUTHORIZED`.

### API-08 · `POST /api/auth/logout`

Требует действительной сессии. Удаляет cookie в браузере и возвращает `204 No Content` без тела; без сессии — `401 UNAUTHORIZED`. Серверного списка отозванных сессий сейчас нет.

### API-09 · `DELETE /api/users/{id}`

Удаляет свой аккаунт и связанные подписки. **Успех:** `204 No Content` без тела. Неизвестный или чужой ID — `404 NOT_FOUND`. После удаления прежний cookie остаётся в браузере до выхода или истечения срока, но профиль и данные по нему уже недоступны.

### API-10 · `GET /api/subscriptions`

**Назначение:** получить подписки текущего пользователя. Параметры и тело не требуются; чужие подписки в список не попадают.

**Успех:** HTTP `200 OK`. Возвращается JSON-массив в порядке создания.

```json
[
  {
  "id": "sub_1",
  "userId": "user_1",
  "subName": "YandexMusic",
  "subDescription": null,
  "subCost": 30000,
  "subCurrency": "RUB",
  "subPeriod": {
    "count": 1,
    "units": "months"
  },
  "subIsTrial": false,
  "subStartDate": "2022-11-05",
  "subEndDate": "2022-12-05",
  "subAutopayment": false,
  "subPaymentMethod": {
    "bankName": "AlphaBank",
    "cardNumber": "****3242"
  },
  "subProductUrl": null,
  "subRemainder":{
    "remainderOn": true,
    "remainderDaysInAdvance": 3
  },
  "createDate": "2022-11-06",
  "updateDate": "2022-11-06"
}
]
```

**Если список пуст:** HTTP `200 OK`, тело `[]`.

**Другие методы, кроме GET и POST:** HTTP `405 Method Not Allowed`, `Allow: GET, POST`.

### API-11 · `GET /api/subscriptions/{id}`

**Назначение:** получить подписку по её идентификатору.

**Запрос:** `GET /api/subscriptions/sub_1`.

**Успех:** HTTP `200 OK`, объект `Subscription`.

**Если ID не найден или подписка принадлежит другому пользователю:** HTTP `404 Not Found`.

```json
{
  "error": {
    "code": "NOT_FOUND",
    "message": "Subscription not found"
  }
}
```

**Другие методы, кроме GET, PATCH и DELETE:** HTTP `405 Method Not Allowed`, `Allow: GET, PATCH, DELETE`.

### API-12 · `POST /api/subscriptions`

**Назначение:** создать новую подписку для пользователя из сессии. Поле `userId` в теле не нужно; если оно передано, сервер заменяет его ID текущего пользователя.

**Заголовок:** `Content-Type: application/json`.

**Тело запроса:**

```json
{
  "subName": "YandexMusic",
  "subDescription": null,
  "subCost": 30000,
  "subCurrency": "RUB",
  "subPeriod": {
    "count": 1,
    "units": "months"
  },
  "subIsTrial": false,
  "subStartDate": "2022-11-05",
  "subEndDate": null,
  "subAutopayment": false,
  "subPaymentMethod": {
    "bankName": "AlphaBank",
    "cardNumber": "****3242"
  },
  "subProductUrl": null,
  "subRemainder":{
    "remainderOn": true,
    "remainderDaysInAdvance": 3
  }
}
```

**Логика обработки:**

1. Проверить тип содержимого `application/json`.
2. Прочитать JSON.
3. Отклонить некорректный JSON, неизвестные поля или несколько JSON-значений в одном теле.
4. Удалить пробелы в начале и конце названия и проверить значения полей.
5. Сгенерировать `id`, заполнить тех. даты, сохранить подписку в PostgreSQL.
6. Вернуть созданный объект.

**Успех:** HTTP `201 Created`.

Сейчас Go-сервер возвращает заголовок `Location: /subscriptions/sub_1` (без `/api`); канонический адрес для последующего чтения — `/api/subscriptions/sub_1`. Ответ — полный объект `Subscription`, включая `userId` владельца.

**Неверные данные:** HTTP `400 Bad Request`, `VALIDATION_ERROR`.

**Неверный JSON, неизвестные JSON-поля или неправильные типы:** HTTP `400 Bad Request`, `INVALID_JSON`.

### API-13 · `DELETE /api/subscriptions/{id}`

**Назначение:** удалить свою подписку по её идентификатору.

**Запрос:** `DELETE /api/subscriptions/sub_1` без тела.

**Успех:** HTTP `204 No Content`, тело отсутствует. После удаления подписка не возвращается в `GET /api/subscriptions` и `GET /api/subscriptions/{id}`.

**Если ID не найден, подписка чужая или уже удалена:** HTTP `404 Not Found`, `NOT_FOUND` с сообщением `Subscription not found`.

**Другие методы, кроме GET, PATCH и DELETE:** HTTP `405 Method Not Allowed`, `Allow: GET, PATCH, DELETE`.

### API-14 · `PATCH /api/users/{id}`

**Назначение:** частично изменить существующий профиль. Запрос требует `Content-Type: application/json` и хотя бы одно поле для изменения.

```json
{
  "userSalary": 12000000,
  "userNotifications": { "notifsEnableAny": false }
}
```

Можно передавать `userName`, `userCurrency`, `userSalary` и `userNotifications`. Внутри `userNotifications` можно передать только изменяемые поля: `notifsEnableAny`, `notifsEnableDefault`, `notifsDaysInAdvance`. Поля, которых нет в JSON, сохраняют прежнее значение. Для `userSalary` значение `null` очищает ранее указанный доход. Для `userName`, `userCurrency` и полей уведомлений `null` недопустим. Применяются те же ограничения, что при создании пользователя. `id` и `createDate` не меняются; `updateDate` устанавливается в текущую дату UTC.

**Успех:** `200 OK` и полный обновлённый объект `User`. Неизвестный или чужой ID — `404 NOT_FOUND`; занятое имя у аккаунта с паролем — `409 USERNAME_TAKEN`; пустой объект или неверные значения — `400 VALIDATION_ERROR`; неверный JSON, тип или неизвестное поле — `400 INVALID_JSON`; неверный `Content-Type` — `415 UNSUPPORTED_MEDIA_TYPE`.

### API-15 · `PATCH /api/subscriptions/{id}`

**Назначение:** частично изменить существующую подписку. Запрос требует `Content-Type: application/json` и хотя бы одно поле для изменения.

```json
{
  "subCost": 35000,
  "subPeriod": { "count": 2 },
  "subDescription": null
}
```

Можно передавать все поля подписки, принимаемые при `POST`, кроме серверных `id`, `createDate`, `updateDate`. Отсутствующие поля сохраняются. Вложенные `subPeriod`, `subPaymentMethod` и `subRemainder` обновляются по переданным внутренним полям. Значение `null` очищает необязательные `subDescription`, `subPaymentMethod`, `subProductUrl`; для обязательных полей оно недопустимо. `subEndDate: null` пересчитывает конец по начальной дате и периоду. Если изменить `subStartDate` или `subPeriod` и не передать `subEndDate`, он тоже пересчитается. Явно переданная конечная дата сохраняется после проверки. `id` и `createDate` не меняются; `updateDate` устанавливается в текущую дату UTC. Применяются правила валидации из `POST /api/subscriptions`.

**Успех:** `200 OK` и полный обновлённый объект `Subscription`. Неизвестный или чужой ID — `404 NOT_FOUND`; пустой объект или неверные значения — `400 VALIDATION_ERROR`; неверный JSON, тип или неизвестное поле — `400 INVALID_JSON`; неверный `Content-Type` — `415 UNSUPPORTED_MEDIA_TYPE`.

## 4. Единый формат ошибок

Все ошибки, обрабатываемые API, возвращаются как объект:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Subscription name is required"
  }
}
```

| HTTP-статус | `error.code` | Когда возникает |
|---|---|---|
| `400` | `INVALID_JSON` | Некорректное тело JSON, неизвестное поле, неправильный тип поля, превышен лимит чтения JSON |
| `400` | `VALIDATION_ERROR` | Некорректные данные аккаунта или подписки: пустое имя, короткий пароль, неположительная сумма, неверная дата, валюта или период оплаты |
| `401` | `UNAUTHORIZED` | Нет действительной сессии для защищённого маршрута |
| `401` | `INVALID_CREDENTIALS` | Неверное имя пользователя или пароль при входе |
| `404` | `NOT_FOUND` | Неизвестный маршрут, пользователь или подписка; попытка получить чужой ресурс |
| `405` | `METHOD_NOT_ALLOWED` | Метод недоступен для маршрута; дополнительно возвращается заголовок `Allow` |
| `409` | `USERNAME_TAKEN` | Имя уже используется для входа с паролем |
| `409` | `PASSWORD_ALREADY_SET` | Повторное добавление пароля текущему аккаунту |
| `415` | `UNSUPPORTED_MEDIA_TYPE` | Основной media type в `Content-Type` запроса с телом не равен `application/json` |
| `500` | `INTERNAL_ERROR` | Ошибка операции с PostgreSQL; сообщение `Storage unavailable` |

**Сообщения в текущей реализации** (для интеграционных проверок):

| Ситуация | `error.message` |
|---|---|
| Пустое `userName` | `User name is required` |
| `userName` длиннее 20 символов | `User name must not exceed 20 characters` |
| Указан `userSalary <= 0` | `Salary must be greater than zero` |
| `notifsDaysInAdvance < 0` | `Notifications days in advance must not be negative` |
| Пользователь не найден | `User not found` |
| Нет сессии | `Sign in required` |
| Неверное имя или пароль | `Invalid user name or password` |
| Имя для входа занято | `User name is already taken` |
| Пароль уже установлен | `Password is already configured` |
| Пароль короче 8 символов или длиннее 256 байт | `Password must contain 8 to 256 characters` |
| Пустое `subName` | `Subscription name is required` |
| `subName` длиннее 20 символов | `Subscription name must not exceed 20 characters` |
| `subCost <= 0` | `Subscription cost must be greater than zero` |
| `subCurrency` не равна `RUB` | `Currency must be RUB` |
| Неверная дата начала | `Start date must be a valid date in YYYY-MM-DD format` |
| Неверный `subPeriod` | `Subscription period must have a positive count and units days, months or years` |
| Некорректный JSON | `Invalid JSON request body` |
| Неверный `Content-Type` | `Content-Type must be application/json` |
| Подписка не найдена | `Subscription not found` |
| Маршрут не найден | `Route not found` |
| Недопустимый метод | `Method not allowed` |

## 5. Примеры проверки

Запустите сервер по инструкции в `backend/README.md`. Для запросов с `curl` используйте HTTPS-адрес развёрнутого приложения: сессионный cookie имеет атрибут `Secure`. На локальном `http://localhost:8080` удобнее проверять сценарии через браузер и фронт.

Пример для терминала macOS/Linux или Git Bash; замените адрес и ID значениями из ответов:

```bash
BASE_URL='https://your-pingo-host.example'

# Доступен без входа
curl -i "$BASE_URL/api/health"

# Регистрация создаёт аккаунт и сохраняет cookie в локальный файл
curl -i -c pingo.cookies -H 'Content-Type: application/json' \
  -d '{"userName":"Dasha","password":"long-password-123"}' \
  "$BASE_URL/api/auth/password/register"

# Без cookie защищённый API вернёт 401
curl -i "$BASE_URL/api/auth/me"

# С cookie возвращается свой профиль
curl -i -b pingo.cookies "$BASE_URL/api/auth/me"

# Создание подписки; userId сервер возьмёт из сессии
curl -i -b pingo.cookies -H 'Content-Type: application/json' \
  -d '{"subName":"ChatGPT","subCost":200000,"subPeriod":{"count":1,"units":"months"},"subIsTrial":false,"subStartDate":"2026-11-25"}' \
  "$BASE_URL/api/subscriptions"

curl -i -b pingo.cookies "$BASE_URL/api/subscriptions"
curl -i -b pingo.cookies -X PATCH -H 'Content-Type: application/json' \
  -d '{"subCost":250000}' "$BASE_URL/api/subscriptions/sub_1"
curl -i -b pingo.cookies -X DELETE "$BASE_URL/api/subscriptions/sub_1"
curl -i -b pingo.cookies -X POST "$BASE_URL/api/auth/logout"
```

Файл `pingo.cookies` содержит действующую сессию: храните его локально и не добавляйте в Git. Для проверки входа через Telegram откройте в браузере `$BASE_URL/api/auth/telegram/login`; запрос `curl` не проходит интерактивный вход Telegram.

## 6. Критерии приёмки

- [ ] `GET /api/health` → `200` и `{"status":"ok"}` без сессии.
- [ ] `POST /api/auth/password/register` → `201`, новый ID формата `user_N`, `Location`, cookie `pingo_session`; повторное имя без учёта регистра → `409 USERNAME_TAKEN`.
- [ ] `POST /api/auth/password/login` → `200` с правильным паролем и `401 INVALID_CREDENTIALS` с неправильным.
- [ ] `GET /api/auth/telegram/login` перенаправляет на Telegram; успешный callback возвращает cookie, ошибочный вход перенаправляет на `/login?error=telegram_auth_failed`.
- [ ] `GET /api/auth/me` → собственный профиль с cookie, без него → `401 UNAUTHORIZED`; пароль и хеш в JSON отсутствуют.
- [ ] `POST /api/auth/password/setup` добавляет пароль текущему Telegram-аккаунту; последующий вход по паролю возвращает тот же `id`.
- [ ] `GET /api/users/{id}` → `200` для своего профиля и `404` для чужого или неизвестного.
- [ ] `PATCH /api/users/{id}` → `200`, изменены только переданные поля; повторный `GET` возвращает обновлённый профиль.
- [ ] `DELETE /api/users/{id}` → `204` для своего профиля; связанные подписки удаляются.
- [ ] Неизвестные поля `userNotifications` → `400 INVALID_JSON`.
- [ ] `GET /api/subscriptions` → `200`, пустой список как `[]`; подписки другого пользователя отсутствуют.
- [ ] `POST /api/subscriptions` → `201`, новый ID, `Location` и `userId` из сессии, даже если в теле передан чужой ID.
- [ ] Созданная подписка доступна через `GET /api/subscriptions/{id}`.
- [ ] `PATCH /api/subscriptions/{id}` → `200`, изменены только переданные поля; изменение периода пересчитывает конечную дату.
- [ ] `DELETE /api/subscriptions/{id}` → `204` без тела; повторное удаление и чтение по ID → `404`.
- [ ] `GET`, `PATCH` и `DELETE` чужой подписки → `404 NOT_FOUND`.
- [ ] `POST /api/auth/logout` → `204`, после этого браузер больше не передаёт сессию.
- [ ] Список возвращает объекты в порядке создания.
- [ ] Неизвестный ID → `404` и JSON-ошибка.
- [ ] Неверная сумма, дата, название → `400 VALIDATION_ERROR`.
- [ ] Некорректный JSON → `400 INVALID_JSON`.
- [ ] Неверный тип содержимого → `415 UNSUPPORTED_MEDIA_TYPE`.
- [ ] Неподдерживаемый HTTP-метод → `405` и заголовок `Allow`.
- [ ] После перезапуска сервера созданные пользователи и подписки доступны по прежним ID.
- [ ] `go test ./...` проходит без ошибок.

## 7. Что не входит в контракт v1

В текущей версии **нет** восстановления или смены пароля, серверного отзыва сессий, календаря, категорий, аналитики, отправки уведомлений, парсинга SMS и банковских операций, фильтрации и пагинации. Настройки уведомлений и напоминаний сохраняются, но сами уведомления не отправляются. Объекта категорий подписок пока нет.

Эти возможности описываются в функциональных требованиях целевого Pingo и получат собственные API-контракты перед реализацией. Документы продукта: `docs/FUNCTIONAL_REQUIREMENTS.md`, `docs/NON_FUNCTIONAL_REQUIREMENTS.md`.
