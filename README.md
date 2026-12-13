# Pingo

Pingo — веб-приложение для учёта подписок. Go-сервер предоставляет REST API и раздаёт собранный React-фронтенд; данные хранятся в PostgreSQL. Пользователь может управлять подписками, получать почтовые напоминания и смотреть аналитику расходов.

## Что умеет приложение

- Регистрация и вход по имени пользователя и паролю; вход через Telegram при настроенном боте и HTTPS-адресе.
- Подписки с периодом, стоимостью в копейках, способом оплаты, напоминанием и категорией. Для подписки без автоплатежа можно указать дату ручного продления.
- Отдельная вкладка аналитики: предполагаемые прошедшие списания, будущий план, распределение по категориям и динамика по месяцам. Ошибочно учтённое списание можно исключить. Pingo не получает выписку банка: прошедшие платежи выводятся из расписания подписок.
- Подтверждение почты кодом, почтовые напоминания, смена почты и восстановление пароля по подтверждённому адресу.
- Светлая и тёмная темы.

## Быстрый запуск через Docker

Нужен Docker Desktop с запущенным Linux engine. Из корня репозитория:

```powershell
if (-not (Test-Path backend/.env)) { Copy-Item backend/.env.example backend/.env }
# Заполните backend/.env: прежде всего SESSION_SECRET и настройки Telegram.
docker compose up --build -d
curl.exe -i http://localhost:8080/api/health
```

Откройте http://localhost:8080. Docker Compose поднимает локальный PostgreSQL и приложение, а `DATABASE_URL` из `backend/.env` заменяет локальным адресом контейнера БД. Данные PostgreSQL сохраняются в Docker volume `pingo_pg_data` при `docker compose down`. Команда `docker compose down -v` **удалит эти данные**.

В `backend/.env.example` указаны образцы значений, а не работающие ключи. Для старта серверу нужны `DATABASE_URL`, `TELEGRAM_CLIENT_ID`, `TELEGRAM_REDIRECT_URL`, `TELEGRAM_RELAY_URL`, `TELEGRAM_RELAY_SECRET` и `SESSION_SECRET`. Даже при использовании только входа по паролю текущая конфигурация сервера требует заполнить поля Telegram; для реального входа через Telegram нужны действующие настройки бота и Cloudflare Worker. Не добавляйте `backend/.env` в Git.

## Разработка с Neon и Vite

Нужны Go 1.25+ и Node.js с npm. Если `backend/.env` ещё нет, скопируйте туда шаблон. Укажите в `DATABASE_URL` полный URL PostgreSQL из Neon и заполните обязательные настройки выше. Затем в двух терминалах:

```powershell
cd backend
go run ./cmd/server
```

```powershell
cd frontend
npm ci
npm run dev
```

Откройте http://localhost:5173. Vite направляет запросы `/api` на `http://localhost:8080`; адрес можно изменить через `API_PROXY_TARGET` в `frontend/.env` (шаблон — `frontend/.env.example`). При отдельном запуске Go без собранного фронтенда используйте именно Vite-адрес. Сервер применяет новые SQL-миграции при запуске; отдельно это можно сделать из `backend` командой `go run ./cmd/migrate`.

Для запуска **контейнера с Neon** вместо локального PostgreSQL см. [инструкцию бэкенда](backend/README.md#configure-the-database-connection). Docker Compose по умолчанию использует локальную БД.

## Структура проекта

| Путь | Назначение |
| --- | --- |
| `frontend/src/pages/` | Экраны входа, регистрации, восстановления пароля, подписок, аналитики и профиля. |
| `frontend/src/components/`, `frontend/src/api/` | Компоненты интерфейса и запросы к API. |
| `backend/cmd/server/` | Запуск Go-сервера и фоновой проверки напоминаний. |
| `backend/internal/handlers/` | HTTP-маршруты, сессии и обработка запросов. |
| `backend/internal/usecase/` | Правила подписок, дат, аналитики, почты и восстановления пароля. |
| `backend/internal/storage/` | Работа с PostgreSQL и миграции в `migrations/`. |
| `backend/internal/category/`, `backend/internal/mail/` | Необязательная классификация через Cloudflare Workers AI и отправка писем по SMTP. |
| `docs/api.md` | Контракт REST API. |

Основные страницы: `/login`, `/register`, `/recover-password`, `/subscriptions`, `/subscriptions/:id`, `/analytics`, `/profile`. API находится под `/api`; например, `GET /api/health` проверяет доступность сервера. Остальные маршруты и форматы запросов описаны в [контракте](docs/api.md).

Категорию можно выбрать при создании подписки или определить автоматически. Без ключей Cloudflare Workers AI сервер использует локальные правила; позже категорию можно изменить вручную. Почтовые коды и напоминания требуют SMTP-настроек в окружении **запущенного сервера**; описание есть в [инструкции бэкенда](backend/README.md#notification-email-verification).

Для публичного входа по паролю нужен HTTPS: сессионная cookie помечена `Secure`. Сервер и фронтенд должны открываться через один защищённый адрес.

## Проверки

```powershell
cd backend
go test ./...
```

```powershell
cd frontend
npm ci
npm run build
```

## Как публиковать изменения

Работайте в отдельной ветке от свежего `main`, затем создавайте Pull Request в `Marchukova01/pingo-public`:

```powershell
git switch main
git pull --ff-only
git switch -c feature/short-description
# Измените нужные файлы.
git add -A
git diff --cached --check
git diff --cached --name-only
git commit -m "feat: describe the change"
git push -u origin feature/short-description
```

После проверки и слияния PR новый код окажется в публичном `main`. Перед каждым коммитом проверяйте список файлов; `backend/.env`, ключи и токены должны оставаться только локально. Этот репозиторий имеет отдельную историю: **не отправляйте сюда ветки из прежнего приватного `pingo`**, где были старые секреты. Если изменения сначала сделаны там, переносите только проверенные файлы.
