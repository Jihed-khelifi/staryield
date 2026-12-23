# Staryield API

Go backend for Staryield: accounts and roles, credits and payments, psychic advisors, **real-time live chat billed per started minute**, custom requests, birth charts and horoscopes, an admin API, and business analytics. It implements the *Formal Specification v1.0* (roles, use cases, the live-chat sequence diagram, the session state machine, FR-01…FR-14 and BR-01…BR-10).

**Stack:** Go 1.26 · Echo v4 · GORM + PostgreSQL (pgx) · Redis (Streams, Pub/Sub, Lua) · Zap · gorilla/websocket · Cloudflare R2 (S3 API) · Argon2id · JWT.

## Quick start

```bash
cp .env.example .env              # local-only values, incl. seed accounts
make up                           # PostgreSQL + Redis (docker compose)
make seed                         # migrations + advisors, credit packs, accounts
make run                          # http://localhost:8080
```

Point the web app at it with `NEXT_PUBLIC_API_URL=http://localhost:8080` (see `frontend/README.md`).

```bash
make test-unit       # no infrastructure needed
make test-e2e        # full HTTP + WebSocket + SSE suite against PostgreSQL + Redis (parallel shards)
make test-e2e-quick  # the same without the large-dataset tests (-short), for iteration
make test-race       # everything under the race detector
make lint         # gofmt + go vet
```

## Architecture

```
cmd/api, cmd/migrate, cmd/seed        entry points
internal/app                          composition root: explicit dependency injection
internal/api                          router, middleware ordering, central error handler
internal/api/handler                  controllers: decode → validate → call service → encode
internal/api/middleware               request ID, scoped logging, recover, security headers,
                                      CORS, body limit, timeouts, rate limits, CSRF, auth, RBAC
internal/service                      business rules (the server is the authority)
internal/repository                   data layer (GORM), context-propagated transactions
internal/domain                       entities, enums, state machines, billing arithmetic
internal/realtime                     WebSocket/SSE transport, hub, Redis broker, presence, tickets
internal/worker                       billing ticks, expiries, grace periods, settlement retries
internal/analytics                    async batched business-event tracker
internal/astro                        natal charts, houses, aspects, tarot spread, numerology, lunar events
internal/astro/ephem, tz, geo         VSOP87B ephemeris, backzone tzdata, GeoNames gazetteer (embedded)
internal/astro/horoscope              daily horoscope engine (en/fr/es) and the aztro-compatible shape
internal/security, cache, ratelimit, payment, storage, mail, config, logger, apperror, clock
```

* **Layers.** Handlers never touch the database; services never see HTTP; repositories hold no business rules. Services depend on repository interfaces, so every collaborator is passed in through a constructor (`internal/app/app.go` wires the graph; tests wire it with in-memory doubles).
* **Context everywhere.** Every service and repository method takes a `context.Context`. The request timeout middleware sets a deadline that cascades to PostgreSQL (through `database.Conn`) and Redis; WebSocket frames get their own per-frame deadline. Transactions travel in the context (`TxManager.WithinTx`), and post-commit side effects receive a context detached from the finished transaction.
* **Structured, request-scoped logs.** A Zap logger enriched with `request_id`, `route`, anonymised `ip`, `ip_hash`, `user_id` and `role` is stored in the context and used by every layer, including GORM (SQL is logged without bound parameters). The frontend sends `X-Request-ID`, gets it back on every response and error, and reports its own errors to `/api/v1/client-logs`, so a browser error and its server logs share one ID.
* **Errors.** Services return `apperror.Error` values (stable `code`, safe `message`, optional `details`, wrapped cause). The central handler renders `{"error":{"code","message","details","request_id"}}`, adds `Retry-After` when relevant, logs 5xx with the cause and never leaks internals.

### Data model

Defined in `internal/migrations/sql/0001_init.sql` (the spec's ERD page was not included in the PDF, so the model was derived from the use cases and rules):

`users` (role, status, `token_version`) · `user_profiles` (birth data, preferences, avatar) · `refresh_tokens` (rotating families) · `password_reset_tokens` · `psychics` + `psychic_services` · `wallets` (balance, held, free minutes) · **`credit_ledger` (append-only, enforced by trigger — BR-10)** · `credit_packs` · `credit_purchases` · `conversations` · `chat_sessions` · `chat_messages` · `saved_messages` · `custom_requests` · **`psychic_earnings` (append-only — BR-08)** · `analytics_events` · **`audit_logs` (append-only)**.

Integrity is enforced in the database too: CHECK constraints (no negative balances), partial unique indexes (one open session per client and per psychic), unique idempotency keys for ledger entries, purchases, requests and messages.

### Live chat (spec §5, §6)

```
requested ──accept──▶ accepted ──both connected──▶ active ◀──reconnect within grace── disconnected
    │ decline/timeout/cancel                  │ end / credits exhausted        │ connection lost       │ grace expired
    ▼                                          ▼                                └──────────▶ ended ◀────┘
declined · expired · cancelled            ended ──calculate earnings──▶ settled
```

* **Request (FR-09).** Allowed only if the advisor is online *and connected*, not already busy, and the client can pay one minute (free minutes count). Requests are idempotent (`request_key`) and expire after `chat.request_timeout` (BR-04).
* **Start (FR-10).** A session becomes active only when *both* parties have joined it over the realtime connection; the first started minute is charged at that moment.
* **Billing (FR-11, BR-01–BR-03).** The worker charges each *started* minute at `next_billing_at` (rows claimed with `FOR UPDATE SKIP LOCKED`, so several instances can run it). Promotional free minutes are used first. Each charge is a ledger entry with key `chat:<session>:<minute>`, so a minute can never be charged twice. When a minute cannot be paid, the session ends immediately with `credits_exhausted`. Ending a session first charges any minute that has already started.
* **Disconnects (BR-05).** Losing every connection to the session moves it to `disconnected`, pauses billing and opens a grace period; rejoining resumes billing where the paid coverage left off. A presence sweep catches connections lost without a close (e.g. a crashed instance).
* **Settlement (BR-08).** Ending computes duration and credits; settlement records the psychic's earning (the advisor's own commission, `psychics.advisor_commission_percent` (the share the advisor keeps), snapshotted on the session and rounded down for the advisor) and the summary is pushed to both sides.

**Rate per minute.** BR-01 states "one credit equals one minute", while the design shows per-advisor prices (40/55/45 credits/min). The engine bills `rate_per_minute` credits per started minute; it is admin-controlled (BR-09) and the seed uses the design's prices. Set every rate to `1` to apply BR-01 literally.

### Realtime protocol

* **WebSocket** `GET /api/v1/realtime/ws?ticket=…&resume=<last event id>` with subprotocol `staryield.v1`. Tickets come from `POST /api/v1/realtime/ticket`. They are single-use and short-lived, and only their hash is stored in Redis, so no long-lived credential ever appears in a URL. `Origin` is checked against the allow-list (prevents cross-site WebSocket hijacking).
* **SSE fallback** `GET /api/v1/realtime/stream` (cookie auth, `Last-Event-ID` resume); intents then go over REST (`/chat/sessions/:id/messages`, `/typing`, `/realtime/presence`).
* **Envelope** `{ "id", "type", "ts", "ref", "data", "error" }`. Durable events carry a Redis Stream ID as `id`; each user's stream is bounded and expires. Every instance subscribes to Pub/Sub and delivers to its local sockets. On reconnect the server replays from `resume`, merges live events without duplicates, or sends `resync_required` if history was trimmed. If the server's own Pub/Sub link drops, it asks its clients to resync.
* **Client frames** `session.join`, `session.leave`, `message.send` (idempotent `client_msg_id`), `typing`, `message.read`, `ping`. Each frame is acked or rejected with an error frame carrying its `ref`.
* **Server events** `hello`, `session.*` (requested, accepted, started, billed, low_balance, disconnected, resumed, ended, settled, declined, expired, cancelled, participant), `message.created`, `message.read`, `chat.unread` (ephemeral unread totals), `typing`, `wallet.updated`, `custom_request.*`, `psychic.status_changed`, `auth.revoked`, `account.email_verified` (growth: the address was verified, in any browser; docs §13.7), `server.shutdown`, `resync_required`.
* **Robustness.** Ping/pong with read deadlines. Bounded send buffers: slow consumers are closed with 4000. Per-connection frame rate limit, closing with 4008 after repeated abuse. Frame size limit (1009). Per-user connection cap (4009). Revocation closes with 4001. Graceful drain on shutdown with 1001 and a reconnect hint. The server completes the close handshake (it reads what the client still sends, for up to a second, before closing the socket), so a client always gets the close code instead of a connection reset.

### Security

* **Passwords** use Argon2id (RFC 9106) with a policy that matches the sign-up form, a max length (DoS) and a common-password check. Unknown accounts get constant-time dummy verification. Login lockout keys on the account; generic errors prevent enumeration.
* **Sign in with Google** is the server-side OpenID Connect authorization-code flow with PKCE (`internal/oidc`, config `STARYIELD_GOOGLE_*`): no Google script or cookie exists on any web page until the person presses the button. Every attempt is a single-use Redis record (`GETDEL`) bound to the browser by the HttpOnly `sy_oa` cookie; ID tokens are validated strictly (RS256 by `kid` from the provider JWKS, `iss`, `aud`, `azp`, `exp`/`iat`, `nonce`, verified e-mail). The identity key is Google's `sub`, never the e-mail, and an existing account is **never linked by e-mail**: its owner proves the password once (or links from a signed-in session). `users.password_hash = ''` means "no password" (Google-only account): password sign-in fails like a wrong password and every password-gated action answers 409 `password_not_set` until a password is set through the reset flow.
* **Sessions** use short-lived HS256 access tokens and rotating opaque refresh tokens; only hashes are stored. Reusing a refresh token after rotation revokes the whole family. A `token_version` claim gives exact, immediate revocation on logout-all, password change or reset, role change and deactivation. Realtime connections are closed on revocation as well.
* **Cookies** are HttpOnly; Secure with `__Host-`/`__Secure-` prefixes in production. The access cookie is SameSite=Lax; the refresh cookie is SameSite=Strict and scoped to `/api/v1/auth`.
* **CSRF** uses signed double-submit tokens plus an Origin allow-list on every state-changing request.
* **Input** is decoded as strict JSON (unknown fields rejected — no mass assignment), with body size limits, sanitised text (control and bidi characters stripped), parameterised SQL only, keyset cursors and allow-listed enums.
* **Uploads** are content-sniffed, dimension-checked (decompression bombs) and re-encoded to JPEG. Re-encoding strips EXIF and GPS data. Files go to R2 under random keys.
* **Hardening:** strict security headers (CSP `default-src 'none'`, HSTS, nosniff, frame-deny) and `no-store` caching. Rate limits are a Redis token bucket per IP and per user; auth rules fail closed. Proxy headers are trusted only from configured CIDRs. Production config validation refuses development secrets, wildcard origins, insecure cookies, the sandbox payment provider, the in-memory storage and the log mailer.
* **Privacy and audit:** IPs are stored only as keyed hashes, and analytics never contain message content. Admin actions are audit-logged, transcript access requires a stated reason, and the ledger, earnings and audit tables are immutable.

### Analytics (admin dashboard data)

Business events are recorded server-side and cannot be forged by clients. They cover registrations, logins and lockouts, purchases, every chat transition and billed minute, messages (length only), custom requests and profile changes. Browsers may only send allow-listed `web.*` events (page views, funnels, calculator use, errors), which are de-duplicated by `event_id`. Writes go through a non-blocking buffered tracker that batch-inserts. `analytics.Sanitize` drops birth data (`birth_*`), signs, places, coordinates, contact details and search text from every event, whoever sends it.

### Astrology

Everything is computed in-process from embedded data; no third-party API is called and no birth data is stored, cached or logged by the calculators (POST bodies, answered `no-store`).

* **Ephemeris** (`astro/ephem`): VSOP87B (IMCCE, truncated at 1e-8, 216 KB gzipped) for the Sun and planets, Meeus ch. 47 for the Moon and Pluto (via `soniakeys/meeus`, MIT); apparent geocentric longitudes (light time, aberration, FK5, nutation, true obliquity), ΔT from JPL Horizons. Valid 1750–2250 (Pluto 1885–2099). Checked against 380 JPL Horizons positions (planets ≤ 3.3″, Moon ≤ 11″).
* **Time** (`astro/tz`): IANA tzdata built with `PACKRATDATA=backzone` (pre-1970 history per city), embedded; `Resolve` flags skipped and ambiguous wall times and local mean time.
* **Places** (`astro/geo`): GeoNames `cities5000` (70k places, en/fr/es names; CC BY 4.0, attribution in every response that uses it), accent-insensitive prefix and fuzzy search with cursors. The original 173 city slugs (`paris-fr`) still resolve; migration 0006 moves stored ones to GeoNames IDs.
* **Charts**: Placidus (Porphyry beyond the polar circle, reported as `house_system_used`/`fallback_reason`), Whole Sign and Equal houses; aspects with orbs; a time without a place is refused (422 `place_id`); an unknown time gives no angles or houses and flags Sun or Moon signs that change during the possible birth window. The Twelve Houses tarot spread follows the Golden Dawn attributions.
* **Horoscope** (`astro/horoscope`): deterministic daily readings in en/fr/es from the real Moon sign and phase, for the requester's time zone (`?tz=`); yesterday's, today's and tomorrow's are cached in Redis until the end of their day; `GET|POST /aztro?sign=&day=&tz=&lang=` serves the aztro API's fields plus a `staryield{}` block.
* **Rate limits** (per IP, code constants): calculators 30/min (burst 10), places 120/min (burst 40), horoscope and aztro 60/min (burst 20); they fall back to per-instance limits when Redis is down.

Admin dashboard endpoints (served to the admin console, see below):

* `GET /api/v1/admin/reports/overview` — users, revenue by currency, paying clients, credits purchased/spent/refunded, sessions by status and end reason, average duration, acceptance rate and response time, messages, requests, earnings vs commission, top psychics
* `GET /api/v1/admin/reports/daily`
* `GET /api/v1/admin/analytics/timeseries`
* `GET /api/v1/admin/analytics/funnel`
* `GET /api/v1/admin/analytics/top`
* `GET /api/v1/admin/analytics/events`

### Payments

`payment.Provider` abstracts the provider (spec: "Buy Credits → Payment Provider"). Card data never reaches this API. A `sandbox` provider approves checkouts for development; amounts ending in `13` cents decline, for tests. Purchases are idempotent, and wallets are credited exactly once through the ledger. Signed webhooks (`t=…,v1=hmac`, with a replay window) handle async confirmation, failure and refund at `POST /api/v1/webhooks/payments`. Production deployments must plug in a real provider adapter; the config refuses `sandbox` there. Until then, `STARYIELD_PAYMENTS_PROVIDER=disabled` refuses purchases (and webhooks) with a non-retryable `feature_unavailable` error instead of granting free credits.

## API overview (`/api/v1`)

| Area | Endpoints |
| --- | --- |
| Auth | `GET auth/csrf` · `POST auth/register` · `auth/login` · `auth/refresh` · `auth/logout` · `auth/logout-all` · `auth/password/{forgot,reset,change}` · `POST auth/google/start` · `GET auth/google/callback` (always a 303 to the web app) · `GET auth/google/pending` · `POST auth/google/complete` · `GET /me/sign-in-methods` · `DELETE /me/sign-in-methods/google` (Sign in with Google, §23.1) |
| Me | `GET me` · `PATCH me/profile` · `POST/DELETE me/avatar` · `GET me/chart` · `GET me/horoscope` · `GET me/numerology` |
| Credits | `GET credit-packs` · `GET wallet` · `GET wallet/ledger` · `POST/GET credits/purchases` · `POST webhooks/payments` |
| Advisors | `GET psychics` · `GET psychics/:slug` · `PATCH psychic/availability` · `PATCH psychic/profile` · `GET psychic/earnings` |
| Chat | `GET chat/conversations` · `GET chat/unread-count` · `GET chat/conversations/:id/messages[/since]` · `POST chat/conversations/:id/read` · `POST chat/conversations/:id/messages` · `GET chat/conversations/:id/allowance` · `GET chat/psychics/:slug` · `POST/GET chat/sessions` · `GET chat/sessions/:id[/summary]` · `POST chat/sessions/:id/{accept,decline,cancel,end,messages,typing}` · `GET/PUT/DELETE chat/saved[/:messageId]` |
| Realtime | `POST realtime/ticket` · `GET realtime/ws` · `GET realtime/stream` · `POST realtime/presence` |
| Requests | `GET/POST custom-requests` · `GET custom-requests/:id` · `POST custom-requests/:id/{cancel,dispute,accept,decline,deliver}` |
| Astrology | `GET astrology/places[/:id]` · `POST astrology/{natal,numerology,sun-sign,chart}` · `GET astrology/horoscope/:sign` · `GET astrology/events` · `GET/POST aztro` |
| Telemetry | `POST analytics/events` · `POST client-logs` |
| Notifications | `GET me/notifications` · `GET me/notifications/unread-count` · `POST me/notifications/read` |
| Ratings | `POST chat/sessions/:id/review` · `GET psychics/:slug/reviews` · `GET psychic/reviews` |
| Chat media | `POST chat/sessions/:id/attachments` · `POST chat/conversations/:id/attachments` · `GET chat/attachments/:id` · `GET chat/conversations/:id/client` |
| Advisor tools | `GET psychic/analytics` · `GET/POST psychic/withdrawals` · `POST psychic/withdrawals/:id/cancel` |
| Short links | `GET /l/:code` (API root) |
| Admin auth | `admin/auth/{login,enroll,enroll/confirm,verify,session,step-up,logout,sessions,recovery-codes}` |
| Admin | `users[/:id[/credits,/logout-all]]`, `psychics[/:id[/image,/earnings,/analytics,/services]]`, `services/:id`, `credit-packs[/:id]`, `custom-requests[/:id/resolve]`, `chat/sessions[/:id[/transcript,/terminate]]`, `reviews[/:id]`, `withdrawals[/:id/{destination,approve,pay,reject}]`, `broadcasts[/:id]`, `presence`, `campaigns[/:id[/report]]`, `links[/:id[/report]]`, `site/{banners,signup-offer,free-mode,off-session-messages}`, `mail/{health,test}` (e-mail delivery view and test send), `acquisition/overview`, `insights/{audience,engagement,retention,top-users,users/:id}`, `reports/*`, `analytics/*`, `audit-logs` |

Health: `GET /healthz` (liveness), `GET /readyz` (PostgreSQL + Redis).

## Platform extensions

The admin console (`admin.staryield.net`, repository `staryield-admin`), growth tooling, notifications, chat media, ratings and advisor payouts are specified in [`../docs/platform-extensions.md`](../docs/platform-extensions.md), the single API contract shared by this API, the web app and the admin console.

### Admin console security

* **Separate sessions.** `/api/v1/admin/**` ignores the web app's access cookie. Administrators sign in with their password **and a TOTP code** (RFC 6238; enrolment with QR code on first sign-in, ten single-use recovery codes, replayed codes rejected, five attempts per challenge). The session is server-side (`admin_sessions`), held in an HttpOnly `__Host-sy_adm` cookie with `SameSite=Strict`, expires after 30 minutes of inactivity or 8 hours, and is revoked immediately on logout, role change, ban, deactivation or deletion.
* **Admin origin only.** Every admin request must carry an `Origin` from `security.admin_origins`; pages on any other site, the web app included, cannot reach admin routes with an administrator's cookies. An optional `security.admin_ip_allowlist` restricts admin routes further.
* **Step-up.** Bans, deletions, credit adjustments, creating administrators, transcript access, payout details and approvals, and broadcasts to everyone require a TOTP verification within the last 10 minutes (`403 step_up_required` otherwise).
* **Secrets at rest.** TOTP secrets and advisor payout destinations are encrypted with AES-256-GCM (`security.data_encryption_key`), bound to their owner's ID. Recovery codes are stored as hashes.
* **Audit.** Admin sign-ins, step-ups, failures and every mutation are written to the append-only audit log with the acting administrator.

### Growth, notifications and chat media

* **Campaigns and short links.** `GET /l/:code` records a click (keyed visitor hash, device class, referrer host; crawlers and link unfurlers are flagged as bots) and redirects to the UTM-tagged landing page with a `sy_click` id. The web app keeps the first touch and sends it on sign-up, so reports follow click → sign-up → credit purchase per link, campaign and source, with cost per sign-up and ROAS for budgeted campaigns.
* **Notifications** are queued to an in-process asynchronous dispatcher (bounded buffer, batch insert, then realtime `notification.created`); a full buffer drops with an error log rather than slowing the triggering request. Clients render text from `kind` + `data` in the viewer's language; admin broadcasts carry English, French and Spanish copy.
* **Chat images** are content-sniffed, size- and dimension-checked, re-encoded (EXIF/GPS stripped) and stored under random keys in the private `R2_CHAT_IMAGES_PRIVATE` bucket. They are only streamed by the API to the two participants of the conversation; administrators cannot open them.
* **Advisor portraits** uploaded by administrators are re-encoded and stored in the public `R2_ADVISOR_IMAGE` bucket.

### Support desk (revisions 3.0, spec §16)

* **Contact form → ticket.** `POST /support/tickets` stores a sealed ticket (address and message AES-GCM, keyed hashes for grouping) and e-mails the support inbox; the acknowledgement carries the requester's private link (`{site}/{lang}/support/{reference}#t=<token>`). The token is 32 random bytes, stored as a keyed hash (a sealed copy lets the same link be e-mailed again: valid `support.link_ttl`, extended — not rotated — on every e-mail) and compared in constant time; every failure answers the same 404.
* **Admin queue.** `GET admin/support/tickets` (keyset pages; status list, topic, priority, assignee, user, `q` = reference / e-mail through the keyed hash / subject words, sorts newest, oldest, waiting) and `GET admin/support/summary` (cached 15 s, generation-keyed so every write invalidates it) never decrypt anything. Reading a ticket, replying and noting need a fresh step-up; `support_ticket.viewed` is audited at most once per admin and ticket every 10 minutes. `PATCH` is optimistic (`expected_version` → 409 `version_conflict`) and the assignee must be an active administrator.
* **Requesters.** `me/support/tickets…` (matched on `user_id` only) and the private link both return only public messages (the SQL excludes internal notes and system entries); staff appear as "Staryield Support (First name)". A requester reply re-opens the ticket and e-mails the assignee or the inbox; closed tickets answer 409 `invalid_state`; threads hold at most 200 messages.
* **Maintenance.** The hourly `support-maintenance` job closes resolved tickets after 7 days, deletes closed tickets after `support.retention` (messages cascade) and fills masked addresses of tickets created before the desk. Messages are append-only (trigger); account erasure deletes the user's tickets; the personal-data export includes them (public messages only).

### Localization

Services keep writing English messages; the error handler and realtime error frames translate `message` and validation field messages into the caller's language (`X-Locale`, else `Accept-Language`; WebSocket `?locale=`). `internal/i18n` holds the French and Spanish catalogues, and `TestEveryServerMessageIsTranslated` scans the source for user-facing literals and fails the build if a translation is missing. Password-reset e-mails follow the user's language.

## Configuration

Configuration comes **only from environment variables**; there is no config file format. Every setting is `STARYIELD_<SECTION>_<KEY>` (for example `STARYIELD_AUTH_JWT_SECRET`), and [`.env.example`](.env.example) lists all of them with their defaults. Durations use Go syntax (`500ms`, `30s`, `15m`, `2h`) and lists are comma-separated. The platform variables `DATABASE_URL`, `REDIS_URL`, `APP_ENV` and `PORT` are used when the `STARYIELD_*` equivalent is unset.

* **Local development:** `cp .env.example .env`. The `api`, `migrate` and `seed` commands read `./.env` at startup (or the file passed with `-env-file`). Variables already set in the shell always win over the file.
* **Railway and other hosts:** set the variables on the service. No file is shipped or read (`.env` is git- and docker-ignored).
* **Precedence**, lowest to highest: built-in defaults (`internal/config/config.go`), Railway defaults, the `.env` file, the process environment.
* **Validation:** an invalid value, or a missing production secret, stops startup with an error naming the variable to fix. Unknown `STARYIELD_*` names, usually typos, are logged as a warning at startup.

On startup the API retries PostgreSQL and Redis with backoff for `STARYIELD_DATABASE_CONNECT_TIMEOUT` / `STARYIELD_REDIS_CONNECT_TIMEOUT` (default 1m), and logs the host it connects to (never credentials).

Production requires `STARYIELD_APP_ENV=production` and the following:

* `STARYIELD_AUTH_JWT_SECRET`, `STARYIELD_SECURITY_CSRF_SECRET`, `STARYIELD_ANALYTICS_IP_HASH_SECRET`, `STARYIELD_PAYMENTS_WEBHOOK_SECRET`
* `STARYIELD_SECURITY_ALLOWED_ORIGINS` (https only) and `STARYIELD_SECURITY_COOKIE_SECURE=true`
* R2 credentials (`STARYIELD_STORAGE_DRIVER=r2`, `STARYIELD_STORAGE_R2_*`), or `STARYIELD_STORAGE_DRIVER=disabled` to refuse uploads; the bucket names `R2_ADVISOR_IMAGE` (public advisor portraits, with `R2_ADVISOR_IMAGE_PUBLIC_URL`) and `R2_CHAT_IMAGES_PRIVATE` (private chat images)
* `STARYIELD_SECURITY_DATA_ENCRYPTION_KEY` (32 random bytes, `openssl rand -hex 32`) and `STARYIELD_SECURITY_ADMIN_ORIGINS=https://admin.staryield.net`
* a real payment provider (or `STARYIELD_PAYMENTS_PROVIDER=disabled`)
* e-mail through Cloudflare Email Service: `STARYIELD_MAIL_DRIVER=cloudflare`, `STARYIELD_MAIL_CLOUDFLARE_ACCOUNT_ID`, `STARYIELD_MAIL_CLOUDFLARE_API_TOKEN` (an API token with **Email Sending: Send**) and `STARYIELD_MAIL_FROM` on a domain onboarded to Email Sending. On the Workers **Free** plan Cloudflare only delivers to verified destination addresses, so sign-up links, password resets and calculator reports to visitors fail with code 10208 until the account is on **Workers Paid**. `noop` discards every e-mail (each one is recorded as cancelled with reason `no_provider` and the API logs an error at start-up); the admin console's **Marketing → E-mail delivery** page shows the driver, what happened to each e-mail type, provider errors with what to fix, and sends a test e-mail.

### Deploying on Railway

The `server` service builds `backend/Dockerfile` (root directory `/backend`, watch pattern `/backend/**`) next to the Postgres and Redis services, in the same region.

* **Detection:** when `RAILWAY_ENVIRONMENT_ID` is present, the defaults become production, secure cookies, HSTS, JSON logs, and client IPs from the edge's `X-Real-IP` header (trusted only from private-range peers). The instance ID becomes `RAILWAY_REPLICA_ID`. A Railway deployment therefore never falls back to development secrets.
* **Variables:**
  * `DATABASE_URL=${{Postgres.DATABASE_URL}}` and `REDIS_URL=${{Redis.REDIS_URL}}`, which point at the private `*.railway.internal` network.
  * The four secrets above, each generated with `openssl rand -hex 48`, and the R2 variables above.
  * `STARYIELD_SECURITY_ALLOWED_ORIGINS=https://staryield.net`, `STARYIELD_SECURITY_ADMIN_ORIGINS=https://admin.staryield.net` and `STARYIELD_APP_FRONTEND_URL=https://staryield.net`.
  * `STARYIELD_SECURITY_DATA_ENCRYPTION_KEY` and `STARYIELD_LINKS_PUBLIC_BASE_URL=https://staryield.net/go`.
  * The storage, payment and mail drivers.
* **Service settings:**
  * healthcheck `/readyz`
  * restart policy `ON_FAILURE` (10 retries)
  * draining 30s, so in-flight requests finish and WebSockets get a `1001` close before `SIGKILL`; clients resume from the Redis stream on the new deployment
  * pending migrations always run at startup, before the API serves traffic, under an advisory lock, so several replicas are safe. The log shows `database schema up to date` with the current version
* **Domain:** serve the API from `api.staryield.net`. Add it as a Railway custom domain. With a DNS-only CNAME the default `x-real-ip` source is right; with Cloudflare's proxy on (orange cloud), `X-Real-IP` is a Cloudflare address shared by many visitors, so set `STARYIELD_HTTP_IP_SOURCE=cloudflare`. The API then believes `CF-Connecting-IP` (and `CF-IPCountry`) only when Railway's edge reports a Cloudflare address in `X-Real-IP`, so requests sent to the `*.up.railway.app` domain cannot forge them. Then build the frontend with `NEXT_PUBLIC_API_URL=https://api.staryield.net`. The session cookies are `SameSite=Lax/Strict`, so browsers only send them when the frontend and API share a registrable domain. `*.up.railway.app` is on the Public Suffix List, so sign-in cannot work from `staryield.net` against the default Railway domain.

#### First administrator

The API never creates accounts on its own. `seed -admin-only` creates the administrator, or resets the password of an existing administrator, and seeds nothing else: no demo advisors, credit packs or demo client. The image has no shell, so run it from your machine against the Postgres service's public URL (Postgres → Variables → `DATABASE_PUBLIC_URL`):

```bash
cd backend
read -rs STARYIELD_SEED_ADMIN_PASSWORD && export STARYIELD_SEED_ADMIN_PASSWORD   # keeps it out of shell history
DATABASE_URL='<DATABASE_PUBLIC_URL>' STARYIELD_SEED_ADMIN_EMAIL=you@staryield.net make seed-admin
```

* **Credentials:** they must come from the shell. The `.env` file is ignored for them, so the example credentials in `.env.example` can never reach production.
* **Checks:** the password policy applies, and the command never promotes an existing client or advisor or reactivates a banned administrator.
* **Re-running:** with a new password, it signs the administrator out everywhere. TOTP enrolment is kept.
* **Audit:** every run is recorded as `admin.bootstrap_created` or `admin.bootstrap_password_reset`, with actor "System".
* **First sign-in** at https://admin.staryield.net enrols TOTP; store the recovery codes.

## Tests

* **Unit tests:** state machines and billing arithmetic, Argon2id/JWT/CSRF, Redis and in-memory rate limiters, realtime stream IDs/replay/hub/presence/tickets and a WebSocket server against fakes, middleware and error rendering, config hardening, analytics batching, payments signatures, cache, storage, cursors, astrology (ephemeris accuracy vs JPL Horizons).
* **End-to-end (`tests/e2e`):** the real app on PostgreSQL + Redis with real WebSocket and SSE clients. A fake clock drives billing deterministically.
  * **Parallel shards.** The suite spends most of its time waiting on PostgreSQL, so by default the test binary migrates the test database once, clones it per shard (`CREATE DATABASE … TEMPLATE`, so the test user needs `CREATEDB`) and runs the tests in `STARYIELD_E2E_SHARDS` child processes (default: half the CPUs, at most 4), one database each; tests within a shard run one at a time as before. The shards are balanced with the measured cost of the slow tests (`testCost` in `tests/e2e/shard_test.go`). `STARYIELD_E2E_SHARDS=1` runs everything in one process. A run that selects one test, lists tests, writes a profile or coverage, or uses `go test -json` stays in one process. The clones (`<test db>_shard<n>`) are dropped after a passing run and kept after a failing one. The test database also runs with `synchronous_commit = off` (it never has to survive a crash).
  * Always pass `-count=1`; the large-dataset tests skip under `-short` (`make test-e2e-quick`).
  * Scenarios:
  * auth, CSRF/Origin, refresh rotation and reuse detection, lockout, password reset, RBAC, profile and avatar
  * the full live chat lifecycle: free and paid minutes, an immutable ledger, read receipts, bookmarks and the summary
  * credit exhaustion, request expiry, decline and cancel
  * disconnect → resume with event replay, and grace expiry
  * WebSocket security and revocation, presence broadcasts, the SSE fallback, concurrent billing vs end
  * purchases, webhooks and refunds, the custom request lifecycle with disputes
  * admin reports and audit, analytics funnels, astrology
  * admin console authentication: admin-origin lock, password + TOTP enrolment and verification, replay and recovery codes, attempt limits, idle timeout, step-up for sensitive actions, session revocation
  * user and advisor management: create, edit, ban/unban, soft delete with anonymisation, hide, feature (directory order), portrait upload to the advisor bucket, services and packs deletion rules, presence
  * campaigns, short links, bot-filtered click tracking, sign-up attribution and funnel reports; audience, engagement, retention and user insights
  * private chat images (EXIF stripped, participants only), formatting preservation, the advisor's client card and presence, ratings and moderation
  * realtime notifications and broadcasts (online-only, targeted, localized), advisor analytics and withdrawals, localized errors over HTTP and WebSocket

### Brevo campaign audience

Use a dedicated Brevo list for Staryield clients. Leave list-entry automations off during setup. Check the numeric attribute `LIFE_PATH` and the text attributes `FIRSTNAME` and `LIFE_PATH_CHALLENGE` used by welcome template #4. The command updates these shared contact fields, including existing names. It uses the first word of the display name, the calculator result and a short English challenge. Missing text uses empty strings and missing numbers use JSON null for template fallbacks. Birth dates stay on the server. This sync does not populate transactional `params`. Check the template's actual variables and unsubscribe link before sending.

Run the one-shot command with the API's database and encryption configuration. Inject `STARYIELD_BREVO_API_KEY` and `STARYIELD_BREVO_LIST_ID` into the command environment. The list ID is independent of the template ID. The image includes `/usr/local/bin/brevo-sync` as a separate executable. Override the API entrypoint for this job.

1. Run `go run ./cmd/brevo-sync` from backend to review counts. The dry run looks up addresses in Brevo but makes no writes.
2. Verify the list ID and removal count. Run `go run ./cmd/brevo-sync -apply` to remove stale list memberships and upsert eligible contacts. This can trigger existing Brevo automations.
3. Run again before each campaign. If the job fails, hold the campaign and rerun after correcting the error. Earlier writes may already have succeeded. Verify the final audience and preview as a known contact before a test send.

Eligible clients are active, verified, confirmed adults with email and marketing enabled. The job excludes closing, deleted, age-restricted, locally suppressed and calculator-unsubscribed addresses. It skips Brevo blocklisted and list-unsubscribed recipients and never clears blocklists. It does not send campaigns or replace transactional mail. Preference changes after the snapshot require another sync.
