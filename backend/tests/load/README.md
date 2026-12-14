# Load and strain tests

These tests drive a **running** API at a constant arrival rate (open model: requests keep arriving whether or not the server keeps up) and check latency and error-rate objectives. A separate check runs `EXPLAIN (ANALYZE)` on the SQL that the repository methods actually build, against a large dataset.

They are behind the `load` build tag, so `go test ./...` never runs them.

## 1. Prepare a large dataset

Use a dedicated database. Never point this at production.

```sh
export STARYIELD_DATABASE_DSN='postgres://postgres:postgres@127.0.0.1:5432/staryield_load?sslmode=disable'
go run ./cmd/migrate up
go run ./cmd/seed                 # advisors, packs, demo accounts
go run ./cmd/seed -profile=large  # hundreds of thousands of users, millions of messages

# A dataset seeded before a feature existed can gain that feature's data
# without being regenerated (runs only the named generators):
go run ./cmd/seed -profile=large -extend "waiting lists,payment transactions"

# Calculator usage analytics (200k visitors, about 1M daily visit rows, 5% converted):
go run ./cmd/seed -profile=large -extend "calculator visitors"

# The calculator ingestion scenario now deletes its own synthetic visitors when
# it ends. A dataset used by earlier versions still holds them (they made the
# 30-day report window cover a large share of web_visitors, which turns the
# plan into a sequential scan and fails TestExplainHotQueries); remove them once:
LOAD_PURGE_LEFTOVERS=1 go test -tags load ./tests/load/ -run TestLoadPurgeLeftoverVisitors -v

# revisions 3.0: support desk — about one ticket per two clients (100k with the
# default profile) with sealed addresses, bodies and short threads:
go run ./cmd/seed -profile=large -extend "support tickets"

# revisions 3.1: conversation reports — about one chat report for every ten
# tickets, each linked to a synthetic client's conversation, its latest session
# and the advisor (statuses mixed; at most one open or pending report per
# client and conversation; some conversations also get an older closed one):
go run ./cmd/seed -profile=large -extend "chat reports"

# revisions 4.0: quotes, likes and advisor aliases on the synthetic conversations
# (details in "Replies, likes and private client aliases" below):
go run ./cmd/seed -profile=large -extend "message replies and likes,client aliases"

# revisions 4.0: notifications — about ten per synthetic user (skewed: most users a
# few, some dozens, a handful hundreds; mixed kinds for the role; 30% unread;
# created over the last 240 days so the 180-day retention job has real work) and
# a push subscription for about 5% of the users. Skipped when load notifications
# already exist (-force adds more). The subscriptions are harmless: their
# endpoints are on push.load.staryield.test, which is not on the push allow-list,
# so the sender refuses them before any network request, and Web Push stays off
# without VAPID keys anyway.
go run ./cmd/seed -profile=large -extend "notifications"

# revisions 5.0: credit purchases and welcome-offer redemptions — about 30% of the
# clients get 1–12 purchases of the canonical packs over 18 months (~8% declined,
# ~2% refunded), and ~15% of them opened with the Welcome Pack and hold a redeemed
# offer (about 390k purchases and 8k redemptions with the default profile). It gives
# the "most popular" aggregation and the top-up catalog's eligibility check real
# volume (TestExplainHotQueries "pricing: …", TestLoadPricing). Needs migration 0026.
go run ./cmd/seed -profile=large -extend "credit purchases"
```

Synthetic accounts are `load-<tag>-pNNNNNN@load.staryield.test` (advisors) and `load-<tag>-cNNNNNNN@load.staryield.test` (clients), all with the password in `seed.LoadPassword`.

## 2. Start the API for load

The normal per-IP and per-user rate limits would answer most load traffic with 429, so scale them up. Use in-memory storage so uploads never reach R2.

```sh
STARYIELD_RATE_LIMIT_SCALE=1000 STARYIELD_STORAGE_DRIVER=memory go run ./cmd/api
```

Rate limiting itself is covered by the e2e suite (`make test-e2e`).

## 3. Run

```sh
# All scenarios, 20 s each, base rates
go test -tags load ./tests/load/ -run TestLoad -v

# Only the query-plan checks
go test -tags load ./tests/load/ -run TestExplain -v

# Heavier: double every rate, one minute per scenario, fail on SLO misses
LOAD_SCALE=2 LOAD_DURATION=1m LOAD_STRICT=1 go test -tags load ./tests/load/ -run TestLoad -v -timeout 30m
```

| Variable | Default | Meaning |
|---|---|---|
| `LOAD_API_URL` | `http://localhost:8080` | API under test |
| `LOAD_ORIGIN` | `http://localhost:3000` | an allowed browser origin (CSRF/Origin checks stay on) |
| `LOAD_DURATION` | `20s` | per scenario |
| `LOAD_SCALE` | `1` | multiplies every arrival rate |
| `LOAD_USERS` | `20` | signed-in virtual users created for client scenarios |
| `LOAD_CLIENT_EMAIL` / `_PASSWORD` | seed demo client | fallback account |
| `LOAD_PSYCHIC_EMAIL` / `_PASSWORD` | seed advisor `ramone` | advisor scenarios |
| `LOAD_DATABASE_DSN` | local `staryield` | database for `TestExplain*` |
| `LOAD_REPORT_DIR` | `results` | JSON reports (git-ignored) |
| `LOAD_STRICT` | off | `1` turns SLO misses into test failures |
| `LOAD_CHAT_PAIRS` | `50` | Live sessions for message and unread delivery, one advisor and one client per pair. Strict runs require every requested pair to connect and every message or unread event to arrive. |
| `LOAD_CHAT_PACE_MS` | unset | Optional interval between sends per participant, with staggered start times. Unset runs a synchronized burst every 250 ms after acknowledgements. |
| `LOAD_CHAT_SETUP_CONCURRENCY` | `50` | Maximum pairs signing in and connecting simultaneously before the message exchange |
| `LOAD_CHAT_MESSAGES` | `20` | Messages per participant for `TestLoadChatFanout`, or per pair with alternating senders for `TestLoadChatUnreadDelivery` |
| `LOAD_LIKE_PAIRS` | `20` | `TestLoadLikeFanout`: client and advisor pairs of the large seed |
| `LOAD_LIKE_ROUNDS` | `20` | `TestLoadLikeFanout`: like and unlike round trips per pair |

### Reproducing the local chat peak

On the ten-core development host used for [V3 verification](../../../docs/v3-verification.md), launch the API with these process environment variables. Keep the default Redis protocol selection. The API uses RESP2 to preserve delivery when a Pub/Sub frame arrives in multiple reads.

```sh
export STARYIELD_DATABASE_MAX_OPEN_CONNS=12 STARYIELD_DATABASE_MAX_IDLE_CONNS=12 GOGC=160
```

Run the generator separately with `LOAD_STRICT=1`, `LOAD_CHAT_PAIRS=1000`, `LOAD_CHAT_MESSAGES=5` and `LOAD_CHAT_SETUP_CONCURRENCY=16`. Leave `LOAD_CHAT_PACE_MS` unset for the synchronized test. Confirm 1,000 pairs and 10,000 deliveries in the report. A higher `GOGC` trades memory for less frequent collection. Size the pool and measure memory and latency again on each deployment host.

## What is measured

- **Scenarios:**
  - `TestLoadPublicCatalog`: advisor directory (first page, deep pages with filters), the featured home selection, horoscopes, the aztro-compatible endpoint, place search, credit packs, and the natal calculator (full chart, spread and numerology per request).
  - `TestLoadDirectoryUnderStatusChurn` (revisions 6.0, §26.3): directory and home selection reads while an advisor flips between online, away and busy (every flip drops the cached order of the snapshot).
  - `TestLoadSignedInClient`: profile, settings, devices, waiting lists, wallet and ledger, conversations, notifications, the personal horoscope and chart, card transactions.
  - `TestLoadAdvisorNotes`: the notes panel (own and shared) plus note writes.
  - `TestLoadChatFanout`: real live chats. Synthetic advisors go online over WebSockets, synthetic clients with credits request sessions, both join, and each side sends messages; the objective is on the time from sending a message to its delivery to the other participant (p95 < 250 ms, p99 < 500 ms, no lost messages). It needs `LOAD_DATABASE_DSN` to pick advisors and clients without an open session.
  - `TestLoadChatUnreadDelivery` uses the same bounded session setup. It times the recipient’s unread event, then checks the unread total over HTTP. The default thresholds match message delivery.
- **How they run:** scenarios in one test run concurrently, like mixed real traffic. Each reports sent, ok, errors and dropped counts, p50/p90/p95/p99/max latency and throughput.
  - Dropped means more than `MaxInFlight` requests were outstanding, which is a sign of saturation.
- **Objectives** (initial):

  | Request type | p95 | p99 |
  |---|---|---|
  | Simple reads | < 100 ms | < 250 ms |
  | Heavier lists | < 150 ms | < 400 ms |
  | Writes | < 200 ms | < 500 ms |
  | Calculators (compute) | < 300 ms | < 600 ms |
  | Chat delivery | < 250 ms | < 500 ms |

  The error rate must stay at or below 0.1 % everywhere.
- **`TestExplainHotQueries`:**
  - Captures each repository query through a GORM dry run and executes `EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON)` 20 times, with the busiest real IDs.
  - Fails on a sequential scan of any table above 10 000 rows, or when the query's p95 execution time exceeds its budget (25 ms; 50 ms for the catalogue snapshot and the advisor statistics).
  - Only read queries are checked: `EXPLAIN ANALYZE` executes the statement.

## Adding a scenario

Write a `Request` (`func(ctx, *Client, i) (status, error)`) and add a `Scenario` with an SLO to the relevant test. Use `Client.Do` for JSON calls; it handles CSRF the same way the web app does. When a new hot query lands, add it to `TestExplainHotQueries`.

### Calculator analytics (revisions 3.0)

`go test -tags load ./tests/load/ -run 'TestLoadCalculator' -v` needs `LOAD_DATABASE_DSN` (the database of the API under test) and the `calculator visitors` seed above. `TestLoadCalculatorIngestion` posts batches of calculator page views, tries, results and campaign landings at 250 + 200 + 100 requests/s (times `LOAD_SCALE`), checks the ingestion latency and that a marker event reaches `web_visitors` within 15 s, while the 12-month reports are read from the database. `TestLoadCalculatorReportsConcurrent` runs twelve 12-month reports at once. `LOAD_CALC_REPORTS=0` drops the uncached report reads from `TestLoadCalculatorIngestion`, to measure ingestion on its own (on one laptop, 6 uncached 300-day reports per second at `LOAD_SCALE=3` saturate the database CPU; production serves reports from a 60 s Redis cache). `TestExplainHotQueries` includes the report and conversions queries.

## Notifications and broadcasts (revisions 4.0)

* `TestLoadNotificationsAndBroadcast` (`notifications_test.go`): notification list, unread count and mark-all-read run at 150 + 250 + 40 requests/s (times `LOAD_SCALE`) while a broadcast fans out. The test queues the broadcast directly in the database with a stale heartbeat, so the API's `broadcast-recovery` job (every minute, needs the API worker enabled) runs the real fan-out; it then checks that the broadcast is `sent` with exactly one notification per recipient. Needs `LOAD_DATABASE_DSN`. `LOAD_BROADCAST_AUDIENCE` (`psychics` by default, or `clients` for ~200k recipients on a dedicated load database) and `LOAD_BROADCAST_WAIT_MINUTES` (default 10) tune it.
* `TestExplainHotQueries` adds `notifications: unread count`, `notifications: page (deep keyset)`, `notifications: retention batch select` (the selection of the 5 000-row delete batch, never the delete itself), `broadcast: recipient chunk` (scan from a cursor, from the start, and an explicit candidate list), `broadcast: recipients count` and `broadcast: stale lookup`, against the `notifications` seed above.

## Support desk (revisions 3.0)

* `TestLoadSupportRequesters` (`support_test.go`): signed-in requesters list and open their tickets and reply (`support_reply` is 20/hour per user: keep `STARYIELD_RATE_LIMIT_SCALE=1000`), plus wrong-token lookups of the private link.
* `TestExplainHotQueries` includes the admin queue (newest, oldest, waiting, every filter, reference/e-mail/subject search, deep keyset pages), the summary, the requester's list and the maintenance claim (`support: …`, see `support_explain_test.go`). The summary is one pass over the table by design: it is cached for 15 s.
* revisions 3.1: `TestLoadChatReports` (`support_reports_test.go`): up to `LOAD_REPORT_CLIENTS` (default 300) distinct synthetic clients that own a conversation file a report (`POST /me/support/chat-reports`; `support_report` is 10/hour per user: keep `STARYIELD_RATE_LIMIT_SCALE=1000`; a repeated report answers 409 `report_exists` and counts as served), poll `GET /me/support/chat-reports?conversation_id=` and list their tickets. `TestExplainHotQueries` adds the `kind=chat_report` queue for every sort and deep page, the open-report lookup and the latest-session lookup (`support: reports …`, `chat: latest session …`); the admin queue itself needs a TOTP console session, so its SQL is checked there.
* The e2e suite has a self-contained 100k-ticket check (`TestSupportDeskLargeDatasetFiltersSortsAndKeysetPagination`); run it with `SUPPORT_LARGE_KEEP=1` to leave the rows in the e2e database for the EXPLAIN checks.

## Replies, likes and private client aliases (revisions 4.0)

Seed the large dataset with quotes, likes and aliases (the generators work on the synthetic clients' conversations already in the database, pick rows from a hash of the row id and the dataset seed, and are safe to run again):

```sh
# about 15% of the text messages quote an earlier message of their conversation,
# about 20% of the text and image messages are liked (a third of them by both
# participants); about 30% of the conversations get an advisor alias for the
# client, sealed like the API seals it (needs the encryption key in the
# environment, as the notes and support generators do):
go run ./cmd/seed -profile=large -extend "message replies and likes,client aliases"
```

* `TestLoadLikeFanout` (`chat_revisions4_test.go`): `LOAD_LIKE_PAIRS` (default 20) synthetic client and advisor pairs with a conversation open both sockets; the client likes a message and waits for the advisor's `message.liked` event, the advisor unlikes and waits for the client's, `LOAD_LIKE_ROUNDS` (default 20) times, one toggle every 250 ms per pair. The objective is the time from the request to the event on the other side (p95 < 250 ms, p99 < 500 ms). `like` is 120/min per user: keep `STARYIELD_RATE_LIMIT_SCALE=1000`. Needs `LOAD_DATABASE_DSN` to pick the pairs.
* `TestExplainHotQueries` includes the reply-target and likes lookups of a page of 50 and of 200 messages, the advisor's inbox with the alias join and the 50-client alias lookup (`chat: reply targets …`, `chat: likes of a page …`, `chat: inbox (advisor with aliases)`, `aliases: lookup …`, see `explain_chat_revisions4_test.go`). They use the busiest conversation and the advisor with the most aliases, and run on random ids when the extension data is absent.
* The e2e suite has self-contained checks at size (`TestRepliesAndLikesAtSize`: 6,000 messages, about 60% replies and half liked; `TestAdvisorInboxWithThousandsOfAliasesIsOneQuery`: 3,000 conversations with 1,800 aliases): query counts per page do not depend on the page size, every quote and like matches the database, and pages stay fast.

## Credit lots (revisions 5.0)

* `TestLoadBilledMinutes` (`credit_lots_test.go`): needs `LOAD_DATABASE_DSN` only (no running API: it builds the application in process and calls `ChatService.BillDue`, the loop the worker runs). It creates `LOAD_BILL_CLIENTS` (default 2000, at most the advisors of the large seed without an open session) synthetic clients with two credit packs and a bonus lot, an active chat session each, and bills `LOAD_BILL_ROUNDS` (default 5) minutes per client with `LOAD_BILL_WORKERS` (default 16) concurrent workers, one billed minute per call. It reports the latency of a billed minute, the throughput and the SQL statements per minute, and checks that every wallet equals the sum of its lots and the ledger has one entry per minute. It removes every row it wrote when it ends; the ledger and the allocations are append-only, so the cleanup runs with `session_replication_role = replica` and needs a PostgreSQL superuser. `LOAD_BILL_SKIP_LOT_CHECK=1` measures a checkout from before credit lots, which leaves the lots alone (use it to compare).
* `TestExplainHotQueries` adds `lots: …` (the consumption read, the purchase-lot lookups, the allocations of an entry, the reconciliation bounds and chunk); `TestExplainCreditLotConsumptionUsesTheIndex` asserts the consumption read uses `credit_lots_consume_idx` in index order, without a sort.
* Migration `0025` on the 200k-user dataset: see the report notes of the change (about 10 s, one lot per wallet with credits).

## Refund requests and the revenue report (revisions 5.0)

* Needs migration `0028` and, for volume, `go run ./cmd/seed -profile=large -extend "credit purchases,payment transactions"` (about 390k purchases and payments). The seeded payments are not linked to the purchases and no lots or allocations exist for them: to time the report on realistic data, link them (`payment_transactions.credit_purchase_id`), give succeeded purchases a `purchase` lot and every `chat_charge` entry an allocation, and add a few thousand `refund_requests` (the throw-away SQL used for the figures in the change report is not kept in the repository).
* `TestLoadRevenueAndRefundQueue` (`refunds_test.go`): builds the application in process and times, `LOAD_REVENUE_RUNS` (default 10) times each, the revenue report (30, 90 and 366 days, and a 30-day window ending 20 days ago, which reconstructs the deferred figure from the allocations since), the console's refund list (open and all) and a client's transactions page with its refund info. Objective: p95 below 1 s for a 30-day report (3 s for 366 days). Needs `LOAD_DATABASE_DSN` and `LOAD_REDIS_URL` (default db 13).
* `TestExplainHotQueries` adds `refunds: …` (the transactions page's newest-request-per-payment and pack lookups, payments by id, the open request of a payment, the client list and the console lists by status/user) and `revenue: …` (one statement per figure of the report over 30 days). Two revenue statements may hash-join with a sequential scan when the window covers a large share of a table; they are listed in `seqScanAllowed` with the reason.

## Free-trial hold (revisions 6.0)

* `TestLoadTrialHold` (`trial_hold_test.go`): needs `LOAD_DATABASE_DSN` (a private copy of the large dataset: the application applies pending migrations to it) and `LOAD_REDIS_URL` (a Redis index of your own; the test is skipped without it). It builds the application in process with a fake clock, because a hold lives minutes and the billing worker must run on demand, and drives `LOAD_HOLD_READINGS` (default 1000, at most the large seed's synthetic advisors without an open reading) trial readings through the whole life of a hold on `LOAD_HOLD_WORKERS` (default 16) concurrent workers: `BillDue` holds them all, every advisor writes two replies (stored held), a third of the clients top up and `ResumeHolds` converts them, the clock passes the deadline and `ExpireHolds` ends the rest, and a third of those clients reveal their replies (a fifth of them press twice at once). It reports the throughput and latency of each step and checks the counts of holds by status, the held messages, one minute charged per conversion, one charge and one earning per reveal and the credit-lot invariant of every wallet. It removes every row it wrote when it ends (the ledger and the allocations are append-only, so the cleanup runs with `session_replication_role = replica` and needs a PostgreSQL superuser) and restores the wallets it touched and the advisors' reading counters.
* `TestExplainHotQueries` adds `holds: …` (the expiry claim, a client's held readings, a page of holds, the messages of a hold on the busiest reading, the pending-purchase probe and the 30-day statistics). They run on the dataset as it is, where the hold tables are empty. `TestExplainTrialHoldPopulated` gives them volume inside a transaction that is rolled back (20,000 holds, 2,000 of them open and overdue) and asserts the plans: the claim reads `chat_sessions_held_idx`, a page of holds the primary key, a hold's messages `chat_messages_session_idx`, a client's held readings an index scan, and the two writes (unlock a hold's messages, count a held message) are index updates. Locked-message reads are the ordinary timeline reads (the held flag is a column of the same rows), already covered by `chat: history before seq` and its neighbours.

## Card payment operations (revisions 6.0, §26.5)

Needs migration 0033. The seeder predates the webhook log, disputes and fraud
warnings, so `TestExplainHotQueries` gives them volume itself when the dataset
has fewer than 1,000 disputes: 300k `webhook_events` over the last days and a
dispute for about one in eight successful credit purchases (a quarter of them
open), written with plain `INSERT … SELECT` into those two tables only
(`seedPaymentOps`, idempotent). The checks (`explain_payment_ops_test.go`) cover
the purchase gate's "open dispute of a user" probe (partial index
`payment_disputes_open_user_idx`), the webhook log pages (all, per provider, per
status, the 24 h counts of the status page from the index alone), the dispute
lists, the disputes of a page of 20 payments (one query), a saved card found by
the hash of its provider reference, and the evidence usage log.

The webhook burst (thousands of deliveries, duplicated, concurrent and out of
order) runs in-process in `tests/e2e/payment_ops_burst_test.go` (it needs the
signed events of the sandbox provider, not a running API).

## Calculator e-mail report and its leads (revisions 6.0, §26.4)

* Needs migration `0035`. `go run ./cmd/seed -profile=large -extend "email leads"` adds one lead for every second synthetic user (60% never subscribed, 30% subscribed, 10% unsubscribed) with placeholder sealed addresses; `TestExplainHotQueries` adds `report leads: …` (the address lookup, the admin list unfiltered, paged, by status, by calculator and by exact address, and a CSV export batch; see `explain_report_leads_test.go`). They are index scans on `email_leads_hash_idx` and `email_leads_recent_idx` (checked at 300k leads).
* `TestLoadReportEmail` (`report_email_test.go`): a burst of `POST /calculators/report-email` (every request recalculates the chart, upserts a lead and queues a sealed e-mail). Default mode (API at `STARYIELD_RATE_LIMIT_SCALE=1000`, one address per request): p95 below 400 ms for the whole path, and the outbox and the lead table must hold exactly one row per accepted request. With `LOAD_REPORT_LIMITS=1` and the API at `STARYIELD_RATE_LIMIT_SCALE=1`: at most 5 requests are accepted (5 per hour per IP), the rest answer 429, and nothing is queued for them. The run deletes the leads and outbox rows it created.
* The e2e suite has the same burst in process (`TestReportEmailBurstKeepsTheQueueBounded`: 40 concurrent requests from one IP, exactly 5 accepted, 5 rows queued).

## Lifecycle messaging and the onboarding checklist (growth)

* Needs migration `0037` (its one-time backfill of `lifecycle_readers` from the settled readings took 0.5–2.5 s for 39k readers out of 71k settled readings on a 100k-client dataset).
* `TestExplainHotQueries` adds `lifecycle: due …` (the job's four due queries as one run builds them, and win-back's third cycle band), `lifecycle: statistics`, `lifecycle: activation funnel (30 days)`, `lifecycle: readings settled recently` and `onboarding: checklist facts` (see `explain_lifecycle_test.go`). On a freshly migrated dataset `lifecycle_messages` is empty.
* `TestExplainLifecyclePopulated` needs at least 50,000 clients. Inside a transaction that is rolled back it backfills the readers, gives half the clients a live session (refresh token) and writes about one message per client (first-reading nudges, verification reminders, invitations with skips and win-backs, with conversions), then asserts that each due query starts from its index (`users_role_created_idx` or `users_status_idx` for the sign-up journeys, `lifecycle_readers_first_idx`, `lifecycle_readers_last_idx`), first batch and keyset continuation alike, that the statistics read `lifecycle_messages_stats_idx`, the funnel `users_role_created_idx` (30 and 90 days), the checklist `users_pkey` the conversion UPDATE `lifecycle_messages_open_idx` and the reconciliation read `chat_sessions_reading_settled_idx`, and it explains a 500-row claim insert. It runs `ANALYZE` on the tables it filled once it has rolled back (the statistics of an analyzed table are not transactional).
* Each query runs five times and the median is checked against its budget (one slow run on a busy machine is not the plan's cost). Typical medians on a 100k-client dataset (4 shared CPUs under load): due queries 1–8 ms, the reconciliation read of the last 3 hours 0.2 ms, statistics 10–40 ms, funnel 40–70 ms (30 days) and 80–150 ms (90 days; the service caches the funnel for a minute), checklist < 0.1 ms, a 500-row claim 2–8 ms.

## Growth: e-mail verification by secure link

* Needs migration `0039`. `go run ./cmd/seed -profile=large -extend "email verification"` gives every synthetic client a verification link in production proportions: about 80% verified (from 3 minutes to 30 hours after signing up; the link consumed), 12% never verified (the link expired unused), 8% holding an open link sent in the last two days. Placeholder payloads; skipped when load links already exist (`-force` adds more).
* `TestExplainHotQueries` adds `e-mail verification: …` (the link lookup by hash; the user's links of the last 24 hours for the resend cooldown and the daily limit; the newest open link that `GET /me` reads for an unverified address) and `admin users: …` (the console's `verified=true|false` filter, first page and page 10, alone and combined with `role=client`; see `explain_email_verification_test.go`). They are index scans on `user_action_tokens_hash_key`, `user_action_tokens_user_issued_idx` (0039, index only), `user_action_tokens_open_idx`, the partial `users_verified_created_idx` / `users_unverified_created_idx` (0039) and `users_role_created_idx`, all under 0.25 ms p95 (checked at 101k users and 100k links).
* Every path of the feature is per user and bounded: opening a link is one hashed-token lookup, one user row lock and one update of the token by primary key; sending one reads at most 5 of the user's links under the same row lock; `GET /me` adds one indexed read for unverified addresses only. Sending is capped per account (60 s cooldown and 5 links in any 24 hours, under the row lock; 5 requests per hour per user at the route) and link openings by the per-IP `auth` limit, all failing closed.
* `TestLoadEmailVerification` (`email_verification_test.go`) needs an API using the log mail driver (the links only exist in the e-mails) and `LOAD_API_LOG` naming its log file; it is skipped otherwise. `LOAD_VERIFY_USERS` accounts (default 300) sign up at 10 per second (bounded by password hashing, not by this feature; retried on 503/429 like the web app), one in four opens a WebSocket, and once the 60 s cooldown has passed each account's link is opened from two devices at the very moment a resend is requested for it (20 accounts per second times `LOAD_SCALE`): the three requests contend for the same user row and token. It fails on any server error, and checks that every account ends verified exactly once (one audit row, one realtime event per listening account) with no open link left. Every path locks the user row before the user's tokens, so the contention queues instead of deadlocking.

  ```sh
  STARYIELD_RATE_LIMIT_SCALE=1000 STARYIELD_MAIL_DRIVER=log STARYIELD_STORAGE_DRIVER=memory go run ./cmd/api >api.log 2>&1 &
  LOAD_API_LOG=api.log go test -tags load ./tests/load/ -run TestLoadEmailVerification -v -timeout 20m
  ```

  On the large dataset (101k users, 100k links; 4 shared CPUs): 300 accounts at 20 per second, p95 14 ms for every request type; 600 accounts at 60 per second (`LOAD_SCALE=3`), p95 37 ms; no server error, every account verified once.

## Referral loop (growth)

* Needs migration `0036`. `TestExplainHotQueries` adds `referrals: …` (the inviter's counters of `GET /me/referrals`, the sign-up checks: code lookup, 24 h burst count, the inviter's network and browser; a friend's referral and qualifying reading, the cap count, the grant claim with `SKIP LOCKED`, the rewards ready to grant, the reconciliation sweep, the admin list unfiltered, by status, held for review and 25 pages deep, and the admin summary). The two summary aggregates (totals by status, top inviters) are one pass over the table by design (admin only) and are listed in `seqScanAllowed`.
* `TestExplainReferralsPopulated` (`explain_referrals_test.go`) gives the tables volume inside a transaction that is rolled back (120,000 synthetic clients, 3,000 inviters, about 117,000 invited friends with every status, one inviter with about 600 friends, a device per inviter and a settled reading for two friends in three) and asserts every plan reads its index (`referrals_referrer_status_idx`, `referral_codes_code_key`, `referrals_referrer_joined_idx`, `referrals_referee_key`, `referrals_grant_idx`, `referrals_joined_idx`, `referrals_recent_idx`, `referrals_status_recent_idx`, `referrals_flagged_recent_idx`) within its budget. Nothing is committed, so it runs against any migrated database: `LOAD_DATABASE_DSN=… go test -tags load ./tests/load/ -run TestExplainReferralsPopulated -v`.
* `TestLoadReferrals` (`referrals_test.go`): `LOAD_USERS` clients ask for their invite code at the same moment (one distinct code each), then `GET /me/referrals` runs at 150 requests/s while friends sign up with the invite links at 10/s (`POST /auth/register` with `attribution.referral_code`); every accepted sign-up must be counted exactly once by its inviter. Run the API with `STARYIELD_RATE_LIMIT_SCALE=1000` (registration is limited per IP).
