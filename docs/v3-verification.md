# V3 implementation checks, 14 December 2026

## Local load tests

The API, PostgreSQL, Redis and generator shared a ten-core development machine. Only synthetic accounts participated. Loopback rate limits were scaled for many users sharing one IP. File storage used the memory driver. These checks do not measure production network, object storage or multi-instance behaviour.

The starting fixture included 30,003 clients, 4,503 advisors, 49,423 chat sessions and 369,930 messages. The directory test changed advisor availability during reads. All 11,046 requests succeeded.

| Workload | Requests | p95 | p99 |
| --- | ---: | ---: | ---: |
| Default order | 3,001 | 2.3 ms | 2.9 ms |
| Online filter | 2,001 | 2.3 ms | 2.8 ms |
| Price order | 1,001 | 2.4 ms | 3.1 ms |
| Rating order | 1,001 | 2.4 ms | 3 ms |
| Featured | 4,001 | 2.5 ms | 3.4 ms |
| Change availability | 41 | 11.4 ms | 17.6 ms |

Each chat run connected 1,000 pairs over 2,000 WebSockets. Each participant sent five messages using conversation IDs. The strict test requires every pair to connect, zero lost messages and recipient delivery below 250 ms at p95 and 500 ms at p99. Synchronized sends used the standard 250 ms interval. Throughput measures the exchange after setup.

| Run | Delivered | Messages per second | p95 | p99 | Outcome |
| --- | ---: | ---: | ---: | ---: | --- |
| Original burst | 10,000 | 1,251 | 1,090 ms | 1,283 ms | Missed both objectives |
| Updated API, default pool and GC | 10,000 | 5,115 | 271.4 ms | 277.8 ms | Missed p95 |
| Local settings, burst | 10,000 | 6,740 | 160.9 ms | 174.1 ms | Passed |
| Local settings, repeat burst | 10,000 | 6,271 | 192.2 ms | 200.1 ms | Passed |
| Local settings, staggered every five seconds | 10,000 | 400 | 7 ms | 10.7 ms | Passed |

The updated API groups independent writes and Redis operations. A regression test splits a Redis Pub/Sub frame across reads to reproduce a missed notification. The client defaults to RESP2 and honors an explicit URL override. The passing bursts used 12 open and 12 idle PostgreSQL connections as limits and `GOGC=160` on the API process. The first burst with these settings also logged garbage collections. The original run used a different fixture and shared the machine with other tests. These measurements do not isolate the effects of individual changes.

Follow the [load test setup](../backend/tests/load/README.md) with an isolated database and a local API. Check that the log confirms all 1,000 eligible pairs before interpreting results. Use fresh credits between tests.

```sh
cd backend
export LOAD_STRICT=1 LOAD_CHAT_PAIRS=1000 LOAD_CHAT_MESSAGES=5 LOAD_CHAT_SETUP_CONCURRENCY=16
go test -tags load ./tests/load/ -run '^TestLoadDirectoryUnderStatusChurn$' -count=1 -v
LOAD_CHAT_PACE_MS=5000 go test -tags load ./tests/load/ -run '^TestLoadChatFanout$' -count=1 -timeout 20m -v
unset LOAD_CHAT_PACE_MS
go test -tags load ./tests/load/ -run '^TestLoadChatUnreadDelivery$' -count=1 -timeout 20m -v
go test -tags load ./tests/load/ -run '^TestLoadChatFanout$' -count=1 -timeout 20m -v
```

The public catalog passed 18,808 requests and the signed-in workload passed 12,611 requests. All 1,600 reaction events arrived. All 9,204 requests in the unread-count mix succeeded. An earlier unread-event test launched 1,000 sign-ins together, failed to establish 658 pairs and incorrectly labeled the result as 1,000 sessions. The message and unread tests now share the same bounded setup and both report the actual connected count. The repeat connected all 1,000 pairs and delivered all 5,000 unread events. Recipient latency was 235.1 ms at p95 and 260.6 ms at p99. Each recipient also fetched the unread total over HTTP.

Pricing and site configuration initially exceeded their latency budgets while build and test processes shared the machine. Both passed with the same thresholds and request rates after the build and unit tests finished. The pricing run served 72,003 requests including the credit catalog, with p95 up to 0.9 ms and p99 up to 1.4 ms. Site configuration served 32,003 requests with p95 at 0.8 ms and p99 at 1 ms. Neither repeat lost requests or returned errors.

## Marketing and pricing

The [marketing frames](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1407-8108) cover the home, About, Reviews, Advisor Integrity Standards and Pricing pages. The mobile and desktop layouts share components. The home form validates date, optional time and birthplace with the natal calculator schema. Its navigation passes data in a URL fragment. A birth time requires a selected place.

Displayed labels use sentence case. Translation keys, technical identifiers, inline sentence fragments and user-authored content retain their original casing. The public dictionary checks covered 3,789 strings in each of English, French and Spanish.

The featured endpoint returns summary figures from the public directory snapshot. The home and reviews pages request up to three recent visible comments for listed advisors with active accounts, across the full rating range. Excerpts include rating, comment and date. They omit account and session identifiers, first names and profile photos. The prompt above the review submit button tells clients to leave private information out. The original advisor profile can still show a first name or nickname and photo.

The local Chromium runs passed 109 checks across live chat, public discovery, FAQ, marketing, pricing, guest access, the quiz, landing layouts and V3 account pages, including reruns. Sixteen chat checks ran separately after correcting a selector for the shortcut’s accessible name. Two pricing checks ran with a local proxy to reproduce an API outage and a disabled signup trial. Another 12 checks passed for off-session chat, refused sends, attachments and sandbox refund flows. Layout checks cover English, French and Spanish. The rendered pages use the catalog and configured prices. Design examples of testimonials and financial assumptions are excluded.

## Publishing and discovery

The admin console was fast-forwarded to `d13af2a` with the local sign-up offer changes preserved. Migration `0050_site_articles.sql` adds the article store. `0051_article_catalog.sql` adds publishing and catalog fields. `0052_chat_pause.sql` enables the pause policy on eligible chats. Apply migrations and roll out the API before either web app. The new admin console depends on the article endpoints and the advisor options endpoint.

An article has one address and one revision for all three locales. A save requires a title, summary and plain-text body in English, French and Spanish. Drafts never appear in public responses. Deletion reserves the address. A concurrent edit prompts the editor to reload before saving again. The admin test opens a second tab to exercise this conflict.

For the cross-app browser check, point the admin Playwright environment at a local seeded API and set `E2E_PUBLIC_SITE_URL` to the running public site. Run `npm run test:e2e -- articles.spec.ts` in the admin repository. A separate anonymous browser checks French content, metadata and the sitemap. The test unpublishes and deletes the article. Use isolated local test accounts and storage.

The public site includes translated articles, author pages, a tool index, 12 zodiac pages and a 78-card tarot library. Category filters preserve the locale. The author URL uses the byline and can change if that byline is edited. The editorial usage views aggregate cover images, categories and authors from articles. The saved chart shares a sign summary and calculator link without birth details. An invite code can be included.

## Start quiz and conversions

Open [the quiz](http://localhost:3001/en/start). The guest story runs from welcome to topic, contextual follow-up, name and birth date, sign insight, feelings, preferences, reading and account creation. The full phone and desktop [screen inventory](v3-screen-inventory.md) also maps the unavailable, chat, free-time warning and credit states. Marketing links can preselect a topic. The configured trial length controls the offer. An explicit save or sign-in transition can retain answers in the same tab for 30 minutes. A reading can be downloaded. Registration persists profile fields and does not create a permanent reading archive.

Open [Start quiz in Analytics](http://localhost:3002/analytics?view=quiz) with admin access. Expand **How to use and read quiz analytics** for definitions, examples, filters and attribution limits. The report counts distinct attempts. Completion means seeing the reading after starting. The denominator is starts. Step loss means no advance among attempts viewing that step. Counts on successive rows can differ because of branching. Exits only count deliberate exit actions. Blocking analytics reduces coverage.

The first-party event contract permits step and action identifiers, a random attempt ID, coarse device and entry categories and timing. The API strips extraneous fields from quiz events. Anonymous and authenticated activity can be linked for attribution. Registrations, chat starts and successful purchases are checked against server records. The outcome window closes at the next linked attempt, 24 hours or report end, whichever is first. A later qualifying chat by that client can count regardless of reader. Gross USD includes qualifying USD purchases after chat before fees. This report does not measure incremental revenue caused by the quiz.

The PostgreSQL report test checks 5,000 synthetic attempts, 12,500 events, 2,500 completions and a one-second median. Local timed runs took about 69–101 ms. These are individual report timings without concurrent production traffic. The integration suite also checks role enforcement, field redaction, duplicate events, invalid filters and the ordering of chat and paid outcomes. A browser check against an isolated database exercised the filters, guide, populated chart and CSV download. The screenshot data is synthetic.

## Regression checks

| Check | Result |
| --- | --- |
| Public app | 3,758 unit tests passed. Type checking, lint, translation and content checks passed. |
| Admin | 1,062 unit tests passed across 123 files, including the source-label and overview checks. Type checking passed. Lint reported four unused variable warnings in the existing Modernize hook. |
| Go | Command and internal package tests, vet and race checks for batch, realtime, Redis, rate limiting, repository and service packages passed. The final PostgreSQL and Redis integration run passed 526 tests with zero skips, including all seven large-dataset cases. |
| Content and directory size | Pagination across 2,400 articles returned all 1,600 public entries once. The picker test searched 5,000 synthetic advisors and rendered 20 rows initially. |
| Build output | Both Next.js production builds passed locally. All 464 registered R2 assets passed validation. Vinext was checked in the earlier pass. The public Next.js postbuild media scan passed. |
| Public sitemap | A local production crawl checked 678 unique localized URLs. All returned HTML with titles, without redirects or a Next.js error boundary. This check does not test authenticated screens or visual fidelity. |
| Focused end-to-end checks | 39 Playwright checks passed across discovery, quiz, top-up and V3 workspace specs. The admin run passed setup, two publishing checks, the quiz guide and filtering check and an additional populated-report check. |
| Browser coverage | Selected Chromium runs covered the admin editor, concurrent editing, sitemap, advisor directory and booking, settings, permissions, signup, credits entry, live messages, attachments, keyboard layout, creator portal, discovery, chart export and accessibility checks. |

After the calculator seed began updating table statistics before calculating the last visit, the fixture loaded 200,000 visitors, 948,510 visit rows and 10,000 conversions in 19.7 seconds. The 12-month report took 1.14 seconds against a 20-second budget. The preceding run was stopped during the last-visit update after more than four minutes. The final support-desk check used 100,000 tickets and measured p95 at 91 ms across 320 concurrent-reader requests.

The first blocked-permission checks encountered a local API with push disabled. All four browser permission checks passed on a separate local API with temporary VAPID keys. No production push delivery was exercised. The partner badge check now creates a request using the seeded creator when no existing conversation is supplied. The test cancels the request before acceptance.

## Design and release coverage

The desktop Figma MCP provided the December canvas, Read me, design system, quiz and supporting references. The [inventory](v3-screen-inventory.md) links all 183 top-level frames and selected components. Screenshots from the local production build cover a sample route through the phone and desktop funnel. The quiz uses the existing secure registration and checkout steps. The local offer is four free minutes. No mock reader, simulated sale or placeholder payment option is shown in production.

Release checks remain for full visual comparison, phone hardware and keyboards, external sign-in, wallet availability, end-to-end paid chat continuity, English-only admin UI, Italian localization, legal review and peak chat capacity on production-like staging hardware. No production deployment or live payment was made.
