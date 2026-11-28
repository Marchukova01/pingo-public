# Pingo

Pingo — учебное веб-приложение для учёта подписок. Интерфейс написан на React и Vite, HTTP API — на Go. Данные хранятся в PostgreSQL. Вход доступен по имени пользователя и паролю; для входа через Telegram нужен отдельно настроенный Cloudflare Worker.

## Структура

- `frontend/` — интерфейс, страницы входа, регистрации, профиля и подписок.
- `backend/cmd/server/` — запуск Go-сервера.
- `backend/internal/` — обработчики HTTP, правила приложения, модели и хранилище.
- `backend/internal/storage/migrations/` — SQL-миграции, выполняемые при запуске сервера.
- `backend/cloudflare/telegram-relay.js` — Worker для обмена кодом авторизации с Telegram.
- `docs/api.md` — актуальный контракт API.
- `Dockerfile` и `compose.yaml` — сборка приложения и локальная PostgreSQL.

## Локальный запуск через Docker

Установите Docker Desktop и запустите Linux-контейнеры. В корне проекта создайте локальный файл настроек:

```powershell
Copy-Item backend/.env.example backend/.env
```

Заполните параметры авторизации в `backend/.env`. Для локальной базы Docker Compose подставляет собственный `DATABASE_URL`; для Neon используйте отдельную строку подключения из Neon Console. Файл `backend/.env` исключён из Git — не добавляйте в него секреты, которые хотите опубликовать.

```powershell
docker compose up --build
```

Приложение откроется на `http://127.0.0.1:8080`, проверка API — на `http://127.0.0.1:8080/api/health`. Локальная PostgreSQL доступна на `127.0.0.1:5432` (база и пользователь `pingo`, пароль `pingo_dev`). Для остановки без удаления данных выполните `docker compose down`.

Для настройки Telegram и запуска Go-сервера без Docker см. [инструкцию бэкенда](backend/README.md). Для разработки интерфейса запустите `npm ci` и `npm run dev` в папке `frontend/`; Vite передаёт запросы `/api` на адрес из `API_PROXY_TARGET` (по умолчанию `http://localhost:8080`).

## Проверки

```powershell
cd backend
go test ./...

cd ../frontend
npm ci
npm run build
```

В репозитории лежат только шаблоны `.env.example`. Для работы с Neon, Telegram и сервером каждому разработчику нужны собственные локальные настройки; действующие пароли и токены не публикуются.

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
