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
curl.exe -i http://localhost:8080/api/auth/me
```

The first request should return `200`; the second returns `401` until you sign in.

## Configure the database connection

From the backend directory, copy the tracked template to a private local file:

~~~powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
~~~

The template contains a placeholder connection URL; replace it with a real URL before running Go directly. For local PostgreSQL from Compose, use `postgresql://pingo:pingo_dev@localhost:5432/pingo?sslmode=disable` as `DATABASE_URL` in the private `.env`. Then start PostgreSQL and the Go API:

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

The database stores profiles, subscriptions, and login credentials. Account and subscription API requests require a session and are restricted to the signed-in user.

To apply pending migrations without starting the HTTP server, run `go run ./cmd/migrate` from `backend`; it reads the same private `.env` file.

## Endpoints and checks

| Method | Path | Success |
|---|---|---|
| GET | `/api/health` | 200, `{ "status": "ok" }` |
| POST | `/api/auth/password/register` | 201, new password account |
| POST | `/api/auth/password/login` | 200, session cookie |
| POST | `/api/auth/password/recovery` | 202, recovery request accepted |
| POST | `/api/auth/password/reset` | 204, password changed |
| GET | `/api/auth/me` | 200, signed-in profile; 401 without a session |
| GET, POST | `/api/subscriptions` | List or create subscriptions |
| GET, PATCH, DELETE | `/api/subscriptions/{id}` | Read, update or delete a subscription |
| POST | `/api/subscriptions/{id}/extend` | Extend a manual subscription to a selected date |
| GET | `/api/analytics` | Scheduled spending for a date range |
| PUT, DELETE | `/api/analytics/exclusions/{subscriptionId}/{date}` | Exclude or restore a past assumed payment |
| GET, PATCH, DELETE | `/api/users/{id}` | Read, update or delete own profile |
| POST | `/api/notification-email` | 202, verification code sent |
| POST | `/api/notification-email/verify` | 200, updated profile |
| DELETE | `/api/notification-email` | 200, updated profile |

All account and subscription endpoints except registration, password login/recovery/reset and health require a valid session. See [`../docs/api.md`](../docs/api.md) for request bodies and response formats.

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

The Go service hashes each Pingo password with a random salt and Argon2id before saving the hash in PostgreSQL `users.password_hash`. The plaintext password is never saved. Use HTTPS for public access: the browser sends credentials to the server and the session is kept in an HTTP-only, `Secure` cookie. `SESSION_SECRET` signs cookies and belongs in the private `backend/.env`, alongside `DATABASE_URL`; it is a server secret, not a user's password. Migration `005_password_accounts.sql` creates the hash column and login-name index at startup. Existing Telegram users can add a password from the profile page.

## Notification email verification

Signed-in users can add an email address in their profile. Pingo sends a six-digit code, valid for 10 minutes; resending is limited to once per minute, and five wrong codes invalidate a request. The address appears on the user profile only after confirmation. A user can remove it or confirm a replacement address. Migration `006_notification_email.sql` creates the required columns and challenge table; it runs automatically at server startup or through `go run ./cmd/migrate`.

To enable code delivery, add these values to private `backend/.env` for local runs, or to the server's environment. Keep the password out of Git:

```env
SMTP_HOST=smtp.yandex.com
SMTP_PORT=465
SMTP_USERNAME=pingo.notifications
SMTP_PASSWORD=<Yandex Mail app password>
SMTP_FROM=pingo.notifications@yandex.com
```

For a `@yandex.com` mailbox, Yandex uses the part before `@` as the SMTP login. In Yandex Mail settings, enable access for mail clients and app passwords, then create an app password of type **Mail** in Yandex ID. Put that app password in `SMTP_PASSWORD`, not the password used to sign in to Yandex. These settings follow [Yandex Mail's SMTP instructions](https://www.yandex.com/support/yandex-360/customers/mail/en/mail-clients/others.html). Port 465 uses TLS from the start; this backend also supports STARTTLS on port 587. If SMTP is unset, the rest of Pingo still starts, but requesting a verification code returns `503 EMAIL_UNAVAILABLE` and reminder delivery stays disabled.

To test SMTP without a running database or an authenticated browser session, run from `backend` on the machine that will send emails:

```powershell
go run ./cmd/mailtest -to pingo.notifications@yandex.com
```

The command reads the private `backend/.env`, sends one message with the subject `Pingo SMTP test`, and prints confirmation only after the SMTP server accepts it. Check the recipient mailbox and spam folder for delivery. If it times out before authentication, check whether that machine or its network allows outbound traffic to `smtp.yandex.com` on port 465 (or 587 with STARTTLS). Do not put the app password in the command line.

To inspect the actual subscription reminder layout, send a clearly labelled sample with fictional subscription data:

```powershell
go run ./cmd/mailtest -to pingo.notifications@yandex.com -demo-reminder
```

Use `-env C:\path\to\backend\.env` when the private environment file is elsewhere. The sample uses the same HTML and plain-text template as production reminders; it does not create a subscription or a delivery-ledger entry. `-no-local-bind` ignores an outdated `SMTP_LOCAL_IP` for this one test command.

If a VPN blocks SMTP but the machine's normal network permits it, set `SMTP_LOCAL_IP` in the private `.env` to the IPv4 address of the Wi-Fi or Ethernet interface shown by `ipconfig`. Pingo will bind only outbound SMTP connections to that interface; leave this setting unset on machines without that routing problem. The address can change when the network changes. This intentionally sends email outside the VPN, so use it only when that is acceptable for your network. The same setting applies to `mailtest` and the running server.

If Yandex returns `535 Invalid user or password`, confirm that `SMTP_PASSWORD` is a **Mail app password created for the sending mailbox**, not its normal Yandex ID password. Confirm that mail-client access and app passwords are enabled in Yandex Mail settings. Yandex documents `pingo.notifications` as the usual login for a `@yandex.com` mailbox; if authentication fails, try the full address `pingo.notifications@yandex.com` in `SMTP_USERNAME`. [Yandex ID says a newly created app password may take 2–3 hours to become active](https://yandex.ru/support/id/ru/authorization/app-passwords.html).

## Email reminders

With SMTP configured, the Go server checks due subscriptions when it starts and every hour afterward. This requires the server process to keep running. Migration `007_reminder_deliveries.sql` creates a delivery ledger and runs automatically at startup. A confirmed notification email, `notifsEnableAny: true`, and `subRemainder.remainderOn: true` are required. The subscription's `remainderDaysInAdvance` controls when the email becomes due. The profile's `notifsEnableDefault` and `notifsDaysInAdvance` are used by the frontend to prefill a new subscription; the backend uses that subscription's saved reminder settings for delivery.

For autopayment, reminders follow the projected `nextPaymentDate`. For manual payment, Pingo reminds before `manualActiveUntil` after the user extends a subscription; before the first extension it uses the stored first-period `subEndDate`. It does not infer a later manual renewal. A due reminder is sent up to the payment date, so a short outage during the reminder window does not lose it. The delivery ledger prevents repeat sends for the same subscription and date once a send is recorded; SMTP failures release the claim for retry. SMTP does not provide an atomic transaction with PostgreSQL, so a crash after SMTP accepts a message but before it is recorded can rarely cause a duplicate. Check the backend log for `Email reminders:` entries if delivery fails. The application password must also be set in the server's environment; a developer's local `.env` is not uploaded automatically.

Each due subscription currently produces its own Russian-language reminder. The message has an HTML layout with a labelled details list and a plain-text fallback. It includes a masked card suffix only when one is saved; it never includes a full card number. Pingo does not yet send one combined digest for several subscriptions.

## Account email and password recovery

The verified `notificationEmail` also serves as the password recovery address. Password accounts must confirm their current password before adding, replacing, or removing it; the replacement is active only after its six-digit code is confirmed. The previous address receives a change notice. Users without a verified address cannot recover a forgotten password by email.

`POST /api/auth/password/recovery` sends an eight-digit code to the verified address when an account exists, but always returns the same `202` response. `POST /api/auth/password/reset` consumes that code, replaces the Argon2id password hash and revokes older sessions. Codes last 10 minutes, can be requested once per minute, and allow five incorrect attempts. Migration `012_password_recovery.sql` adds the challenge table and session revocation timestamp; it runs automatically at server startup or via `go run ./cmd/migrate`. SMTP and `SESSION_SECRET` must be configured on the running server for recovery to work.
