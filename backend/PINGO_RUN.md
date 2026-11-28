# Запуск Pingo с PostgreSQL

Нужен Go 1.25 или новее. Все команды выполняются из каталога `backend`.

## Вариант 1: API и PostgreSQL в Docker

Запустите Docker Desktop в режиме Linux containers:

```powershell
docker compose up --build
```

API доступен на `http://localhost:8080`. PostgreSQL доступен в DBeaver на `localhost:5432`: база `pingo`, пользователь `pingo`, пароль `pingo_dev`. Эти реквизиты предназначены только для локальной разработки. Остановить контейнеры можно командой `docker compose down`. Данные останутся в томе `pingo_pg_data`; `docker compose down -v` удалит его вместе с данными.

## Локальный файл подключения

Из каталога backend скопируйте отслеживаемый шаблон в приватный файл:

~~~powershell
Copy-Item .env.example .env
~~~

Шаблон содержит параметры локальной БД: хост localhost, порт 5432, база pingo, пользователь pingo, пароль pingo_dev. Запуск PostgreSQL и Go-сервиса:

~~~powershell
docker compose up -d postgres
go run ./cmd/server
~~~

Go-сервис автоматически читает backend/.env. Если в PowerShell уже задана переменная DATABASE_URL, она имеет приоритет над файлом. Для проверки изменённого файла выполните Remove-Item Env:DATABASE_URL.

Для Neon замените строку DATABASE_URL в своём .env на полную pooled connection string из Neon Console. Формат: postgresql://USER:PASSWORD@HOST:5432/DB?sslmode=require&channel_binding=require. USER — роль, PASSWORD — пароль, HOST — хост, DB — имя базы. Лучше скопировать строку целиком, чтобы специальные символы в пароле были правильно закодированы. Кавычки вокруг значения не нужны. Каждый разработчик создаёт свой .env; Git его игнорирует.

Команда docker compose up --build использует локальные параметры из compose.yaml, а не Neon URL из .env. Для запуска отдельного контейнера API с Neon используйте:

~~~powershell
docker build -t pingo-api .
docker run --rm --name pingo-api --env-file .env -p 127.0.0.1:8080:8080 pingo-api
~~~

Переменные HOST и PORT, если заданы, относятся к адресу HTTP-сервиса, а не к PostgreSQL.

Таблицы users, subscriptions и schema_migrations создаются SQL-миграциями автоматически при старте API. Поля API хранятся в отдельных типизированных колонках; например, user_salary и sub_cost — bigint в копейках, даты — date, настройки уведомлений — отдельные boolean и bigint поля. Для просмотра в DBeaver откройте схему public, затем таблицу и вкладку Data.

Если в Neon уже есть старые таблицы с колонкой document типа JSONB, сначала выполните файл scripts/reset_pingo_tables.sql в SQL Editor DBeaver, подключённом к базе pingo. Скрипт удалит только таблицы users, subscriptions и schema_migrations в схеме public вместе с данными. После этого перезапустите API: новые миграции создадут таблицы заново. Повторный сброс удалит новые данные тоже.

Проверка API:

```powershell
curl.exe -i http://localhost:8080/health
curl.exe -i http://localhost:8080/subscriptions
```

Тесты и сборка:

```powershell
go test ./...
go build ./...
```
