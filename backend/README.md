# Pingo backend

Go 1.25+ HTTP API backed by PostgreSQL. The server requires `DATABASE_URL` and applies SQL migrations on startup. User profiles and subscriptions persist across restarts. API behavior is described in [`../docs/api.md`](../docs/api.md).

## Start locally with Docker Compose

From the repository root, start Docker Desktop in Linux containers mode. Create `backend/.env` from the template and fill in the Telegram and session settings, then run:

```powershell
docker compose up --build
```

The API and built React app listen at `http://localhost:8080`; PostgreSQL is available at `localhost:5432` for DBeaver. Compose overrides `DATABASE_URL` from `backend/.env` with a local-only development database. It stores database files in the `pingo_pg_data` Docker volume. Run `docker compose down` to stop containers while keeping data. `docker compose down -v` deletes that volume and its data.

Check the API in another terminal:

```powershell
curl.exe -i http://localhost:8080/api/health
curl.exe -i http://localhost:8080/api/subscriptions
```

The health endpoint returns `200`; the subscriptions endpoint returns `401` until you sign in.

## Configure the database connection

From the backend directory, copy the tracked template to a private local file:

~~~powershell
Copy-Item .env.example .env
~~~

For a direct Go run, replace the placeholder `DATABASE_URL` in your private `.env` with `postgres://pingo:pingo_dev@localhost:5432/pingo?sslmode=disable`. Start PostgreSQL and then the Go API:

~~~powershell
docker compose up -d postgres
go run ./cmd/server
~~~

The Go service reads backend/.env automatically. An existing DATABASE_URL environment variable takes precedence. In PowerShell, clear a previously set value with Remove-Item Env:DATABASE_URL before testing a changed file.

For Neon, replace the DATABASE_URL line in your private file with the complete pooled URL from Neon Console. Format: postgresql://USER:PASSWORD@HOST:5432/DB?sslmode=require&channel_binding=require. USER is the database role, PASSWORD is its password, HOST is the Neon hostname, and DB is the database name. Copy the URL as given by Neon so special characters in the password stay encoded. Do not add quotes around the value. Each developer creates their own .env; Git ignores it.

The HOST and PORT environment variables, if set, configure the HTTP listening address; the PostgreSQL host and port are inside DATABASE_URL.

Docker Compose uses the local connection declared in the root `compose.yaml`, so `docker compose up --build` does not use the Neon URL from `.env`.

To run the container against Neon, keep the complete database and auth settings in private `backend/.env`, then run these commands from the repository root:

```powershell
docker build -t pingo-api .
docker run --rm --name pingo-api --env-file backend/.env -e HOST=0.0.0.0 -e PORT=8080 -p 127.0.0.1:8080:8080 pingo-api
```

## Database schema

At startup, `internal/storage/migrations/*.sql` is applied in filename order. `schema_migrations` records applied files. The initial migrations create relational users and subscriptions tables. API fields have typed columns: user_salary and sub_cost are bigint kopecks, dates use date, flags use boolean, and nested API objects map to grouped columns such as notifs_enable_any and payment_bank_name. The public API presents IDs as `user_N` and `sub_N`. To inspect the data in DBeaver, connect to `localhost:5432` (database `pingo`, user `pingo`, password `pingo_dev`) and open the `public` schema. Example query:

```sql
SELECT id, user_name, user_salary FROM users ORDER BY id;
```

If this database already has the earlier JSONB tables, run scripts/reset_pingo_tables.sql in DBeaver against the pingo database before starting the updated API. This one-time reset removes existing Pingo users, subscriptions, and migration history. The next API start creates the new tables. Running the reset again would erase new data.

The database stores profiles, subscriptions, and login credentials. When authentication is configured, API requests require a session and are restricted to the signed-in user.

To apply pending migrations without starting the HTTP server, run `go run ./cmd/migrate` from `backend`; it reads the same private `.env` file.

## Endpoints and checks

| Method | Path | Success |
|---|---|---|
| GET | `/api/health` | 200, `{ "status": "ok" }` |
| POST | `/api/users` | 201, profile and `Location` |
| GET | `/api/users/{id}` | 200 or 404 |
| PATCH | `/api/users/{id}` | 200, updated profile, or 404 |
| DELETE | `/api/users/{id}` | 204, or 404; user subscriptions are removed too |
| GET | `/api/subscriptions` | 200, array |
| GET | `/api/subscriptions/{id}` | 200 or 404 |
| PATCH | `/api/subscriptions/{id}` | 200, updated subscription, or 404 |
| DELETE | `/api/subscriptions/{id}` | 204 or 404 |
| POST | `/api/subscriptions` | 201, subscription and `Location` |

The API uses kopecks for `userSalary` and `subCost`, and defaults currency to `RUB`. `userSalary` is optional; omitted or null values are stored as SQL NULL and returned as JSON null. Errors follow `{ "error": { "code": "...", "message": "..." } }`. Storage failures return `500 INTERNAL_ERROR`.

Request field rules are declared with `validate` tags on the request models and checked by `internal/validation`. Use cases still handle defaults, date calculations, and rules involving multiple fields. `PATCH` validates the merged record with the same field rules as `POST`.

```powershell
go test ./...
go build ./...
```
## Telegram login configuration

Pingo sends Telegram's authorization-code exchange and signing-key requests through the restricted Cloudflare Worker in `cloudflare/telegram-relay.js`. The Worker only calls Telegram's fixed token and JWKS endpoints; it is not an arbitrary URL proxy.

Configure the Worker in the Cloudflare dashboard:

- Set `TELEGRAM_CLIENT_ID` and `TELEGRAM_REDIRECT_URL` as Worker variables.
- Set `TELEGRAM_CLIENT_SECRET` and `RELAY_SECRET` as Worker secrets. The client secret stays in Cloudflare and is not sent by the Pingo Go server.
- Deploy the Worker and use its HTTPS `workers.dev` origin as `TELEGRAM_RELAY_URL`.

Set these values in the private `backend/.env` file (never commit it):

```env
TELEGRAM_CLIENT_ID=...
TELEGRAM_REDIRECT_URL=https://your-host/api/auth/telegram/callback
TELEGRAM_RELAY_URL=https://your-worker.your-account.workers.dev
TELEGRAM_RELAY_SECRET=<same random value as Worker RELAY_SECRET, at least 32 characters>
SESSION_SECRET=<random value, at least 32 characters>
```

`TELEGRAM_REDIRECT_URL` must exactly match a registered Redirect URI in BotFather; register the website origin as a Trusted Origin. Generate separate cryptographically random values for `RELAY_SECRET` and `SESSION_SECRET`, keep them stable, and never paste them into chat or commit them. Pingo requests only `openid profile`; phone-number and bot-messaging permissions are not used.

## Password login

`POST /api/auth/password/register` creates a Pingo account with `userName`, `password`, and optional profile fields. `POST /api/auth/password/login` accepts `userName` and `password`. Both issue the same secure, HTTP-only session cookie as Telegram login. A signed-in Telegram user can call `POST /api/auth/password/setup` with `userName` and `password` to enable password login for the **same** Pingo account. The profile response includes `passwordEnabled` but never the password or its hash. Login names are unique without regard to letter case among accounts that have password login; Telegram display names can repeat.

The Go service hashes each Pingo password with a random salt and Argon2id before saving the hash in Neon `users.password_hash`. The plaintext password is never saved. The browser sends it only over HTTPS and keeps the session in an HTTP-only cookie. `SESSION_SECRET` signs cookies and belongs in the private `backend/.env`, alongside `DATABASE_URL`; it is a server secret, not a user's password. Migration `005_password_accounts.sql` creates the hash column and login-name index at startup. Existing Telegram users can add a password from the profile page.
