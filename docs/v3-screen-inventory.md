# V3 screen inventory

14 December 2026 · [Figma canvas](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1424-19448) · 27 sections, 183 top-level frames and selected overlay and story components.

Add `/en`, `/fr` or `/es` before public paths. Admin URLs have no language prefix. The [verification log](v3-verification.md) separates browser tests, HTTP checks and load measurements.

**Mapped** identifies the route or feature. **Exercised** means a browser test covered a primary path in that group. **Partial** identifies specific gaps. **Shared** and **Reference** describe reusable elements and design notes. None of these labels certifies visual parity for every frame.

## [05e · Quiz funnel /start (onboarding) · phone + desktop](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1786-13764)

**Partial** · The welcome, relationship branch, reading, account and no-reader states were exercised in a browser. Matching uses live featured advisors. Booking, chat and billing share the existing services. External payment methods and a continuous live paid session still need verification.

Open [the quiz](http://localhost:3001/en/start) or [Start quiz in Analytics](http://localhost:3002/analytics?view=quiz). Expand **How to use and read quiz analytics** for the definitions and examples.

| Step | Phone | Desktop | Implementation |
| --- | --- | --- | --- |
| 00 Welcome | [1787:13771](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-13771) | [1787:14876](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14876) | `/start` · Public quiz |
| 01 Topic | [1787:13924](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-13924) | [1787:15027](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15027) | `/start` · Public quiz |
| 02a Love follow-up | [1787:13971](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-13971) | [1787:15071](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15071) | `/start` · Public quiz |
| 02b Ex follow-up | [1787:14014](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14014) | [1787:15111](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15111) | `/start` · Public quiz |
| 03 Reassurance | [1787:14054](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14054) | [1787:15148](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15148) | `/start` · Public quiz |
| 04 Name | [1787:14089](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14089) | [1787:15180](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15180) | `/start` · Public quiz |
| 05 Birth date | [1787:14131](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14131) | [1787:15220](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15220) | `/start` · Public quiz |
| 06 First reveal | [1787:14177](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14177) | [1787:15264](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15264) | `/start` · Public quiz |
| 07 Their sign | [1787:14220](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14220) | [1787:15304](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15304) | `/start` · Public quiz |
| 08 Feeling | [1787:14342](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14342) | [1787:15423](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15423) | `/start` · Public quiz |
| 09 Reassurance 2 | [1787:14391](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14391) | [1787:15470](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15470) | `/start` · Public quiz |
| 10 Experience | [1787:14434](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14434) | [1787:15510](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15510) | `/start` · Public quiz |
| 11 Style | [1787:14471](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14471) | [1787:15544](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15544) | `/start` · Public quiz |
| 12 Loader | [1787:14511](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14511) | [1787:15581](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15581) | `/start` · Public quiz |
| 13 Result | [1787:14653](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14653) | [1787:15720](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15720) | `/start` · Public quiz |
| 14 Sign up | [1787:14707](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14707) | [1787:15772](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15772) | `/start` · Account creation |
| 15 Your matches | [1787:14770](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14770) | [1787:15833](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15833) | `/start` · Matches and waitlist |
| 16 Chat hand-off | [1787:15934](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15934) | [1787:15999](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15999) | `/chatroom` · Chat |
| 17 No reader online | [1787:14837](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-14837) | [1787:15898](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1787-15898) | `/start` · Matches and waitlist |
| 18 Free minutes ending | [1821:14966](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1821-14966) | [1821:15287](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1821-15287) | `/chatroom` · Chat |
| 19 Refill credits | [1821:15027](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1821-15027) | [1821:15457](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1821-15457) | `/chatroom` · Credit overlay |
| 20 Checkout | [1821:15131](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1821-15131) | [1821:15670](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1821-15670) | `/chatroom` · Credit overlay |
| 21 Back in the chat | [1821:15222](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1821-15222) | [1821:15870](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1821-15870) | `/chatroom` · Chat |

Component reference · [Quiz · components](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1786-13765)

## [00 · Wellness components (header, personal band, advisor card)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1424-19449)

**Shared** · Header, personal summary and advisor cards.

## [06 · Advisor side (desktop)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1430-8967)

**Mapped** · Advisor role on `/profile`, `/profile/analytics`, `/profile/settings` and `/chatroom`. The spread picker belongs to the conversation.

- [Spread picker](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1430-9349)
- [Screen / Desktop / Advisor / Chat / cassie](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1431-9063)
- [Screen / Desktop / Advisor / Chat / cassie · share cards open](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-53794)
- [Screen / Desktop / Advisor / Today](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-54001)
- [Screen / Desktop / Advisor / Profile & settings](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-54409)
- [Screen / Desktop / Advisor / Analytics & payouts](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-54897)
- [Screen / Mobile / Advisor / Today](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1667-13092)
- [Screen / Mobile / Advisor / Analytics & payouts](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1667-13450)
- [Screen / Mobile / Advisor / Profile & settings](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1669-13137)
- [Screen / Mobile / Advisor / Chats](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1669-13690)
- [Screen / Mobile / Advisor / Chat · cassie](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1669-13808)

## [00 · Read me](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1407-18112)

**Reference** · Design instructions and responsive menu states in the public header.

- [Read me](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1407-18113)
- [State / Desktop / Tools menu open](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1423-14087)
- [State / Mobile / Menu open](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1423-14169)
- [Dev guide · how this file works](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1584-13290)

## [01 · Marketing & pricing](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1407-8108)

**Implemented** · `/`, `/about`, `/reviews`, `/standards`, `/pricing`. The home page uses the natal calculator and the public advisor feed. Reviews show recent visible comments without client names. Ratings, advisor counts, trial minutes and prices use catalog and site data. Internal pricing notes stay private.

- [Screen / Desktop / Home](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-34342)
- [Screen / Desktop / About](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-34424)
- [Screen / Desktop / Reviews](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-34543)
- [Screen / Desktop / Advisor Integrity Standards](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-34610)
- [Public pricing — Desktop · 1440](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-34682)
- [Public pricing — Mobile · 390](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1407-9480)
- [DEV ONLY — Pricing Logic & Unit Economics](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1407-9560)

## [02 · Free tools (calculators)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1407-9871)

**Mapped** · `/calculators/natal-chart` and `/calculators/astrology`. One screen handles input and result for each calculator.

- [Screen / Desktop / Calculators / Natal Chart Input](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-34733)
- [Screen / Desktop / Calculators / Natal Chart Results](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-34920)
- [Screen / Desktop / Calculators / Astrology Input](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-34971)
- [Screen / Desktop / Calculators / Astrology Results](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1407-10523)

## [03 · Sign up & login](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1407-10983)

**Exercised** · `/signup`, `/signup/password`, `/signup/birth`, `/signup/offer`, `/login`. External identity providers need a configured test account.

- [Screen / Desktop / Auth / Email Entry](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-35024)
- [Screen / Desktop / Auth / Create Password](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-35080)
- [Screen / Desktop / Auth / Create Password / Alt 02](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-35146)
- [Screen / Desktop / Auth / Password Login](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-35195)
- [Screen / Desktop / Auth / Introductory Offer](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-35232)
- [Auth kit · mobile (components, 6 dec)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1595-13267)
- [Screen / Mobile / Auth / Email Entry · v2](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1596-13355)
- [Screen / Mobile / Auth / Create Password · v2](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1596-13477)
- [Screen / Mobile / Auth / Date Of Birth · v2](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1596-13613)
- [Screen / Mobile / Auth / Introductory Offer · v2](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1596-13785)
- [Screen / Mobile / Login Password · v2](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1596-13894)

## [04 · Support & legal](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1407-12251)

**Mapped** · `/faq`, `/contact`, `/disclaimer`, `/terms`, `/privacy` and `/refund-policy`. Legal review remains open.

- [Screen / Desktop / FAQ](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-35370)
- [Screen / Desktop / Contact](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-35439)
- [Screen / Desktop / Legal / Disclaimer](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-35480)
- [Screen / Desktop / Legal / Terms Of Use](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-35576)
- [Screen / Desktop / Legal / Privacy Policy](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-35658)
- [Refund policy — Desktop · 1440](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-35781)
- [DEV ONLY — Refund implementation notes](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1407-13768)

## [00 · SEO shared components + share stories + spread icons](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1383-2974)

**Shared** · Share cards, spread layouts and cover artwork.

- [Shared components](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1383-2847)
- [Share / Story · tarot reading](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1466-17408)
- [Share / Story · life path](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1466-17524)
- [Tarot / Spread layout](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1466-17613)
- [Cover / Illustration](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1498-14472)

## [SEO 01 · Tarot hub  /tarot](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1384-3339)

**Exercised** · `/tarot` links to five spreads and the card library.

- [Tarot hub · Desktop · 1440  /tarot](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-35896)
- [Tarot hub · Mobile · 390  /tarot](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36019)

## [SEO 02 · Tarot spread (states)  /tarot-reading](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1384-4165)

**Exercised** · `/tarot-reading` handles selection, draw and results.

- [Spread · 1 Start · Desktop  /tarot-reading](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36064)
- [Spread · 2 Drawing · Desktop](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36112)
- [Spread · 3 Result + after · Desktop](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36165)
- [Spread · 1 Start · Mobile  /tarot-reading](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36203)
- [Spread · 2 Drawing · Mobile](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36232)
- [Spread · 3 Result + after · Mobile](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36286)

## [SEO 03 · Card meaning + card index  /tarot/cards](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1385-4454)

**Exercised** · `/tarot/cards` and `/tarot/cards/[card]`. All 78 cards have pages. Minor Arcana text combines suit and rank themes.

- [Card meaning · Desktop · 1440  /tarot/cards/the-star](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36346)
- [Card meaning · Mobile · 390  /tarot/cards/the-star](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36409)
- [Card index · Desktop · 1440  /tarot/cards](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36487)
- [Card index · Mobile · 390  /tarot/cards](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36555)

## [SEO 04 · Life path calculator + number meaning](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1386-5043)

**Exercised** · `/life-path-number`, `/life-path-number/[number]`, `/calculators/path-of-life`, `/zodiac/[sign]`. Short numerology links redirect to the canonical pages.

- [Calculator · input + result · Desktop · 1440  /numerology/life-path-calculator](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36721)
- [Calculator · input + result · Mobile · 390  /numerology/life-path-calculator](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36862)
- [Meaning page · Desktop · 1440  /numerology/life-path-7  +  /zodiac/{sign}](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36926)
- [Meaning page · Mobile · 390  /numerology/life-path-7  +  /zodiac/{sign}](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-36993)
- [Screen / Desktop / Calculators / Path Of Life Input](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-37175)

## [SEO 05 · Compatibility picker + pair page](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1387-5545)

**Exercised** · `/compatibility` and `/compatibility/[pair]`. Each pair uses one canonical order. Short aliases redirect.

- [Compatibility picker · Desktop · 1440  /compatibility](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-37251)
- [Compatibility picker · Mobile · 390  /compatibility](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-37328)
- [Compatibility pair · Desktop · 1440  /compatibility/aries-scorpio](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-37401)
- [Compatibility pair · Mobile · 390  /compatibility/aries-scorpio](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-37474)

## [SEO 06 · Articles: index, article, author](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1388-6207)

**Partial** · `/articles`, `/articles/[slug]`, `/articles/authors/[slug]`. Categories use query filters to avoid collisions with article URLs. Author pages list byline matches without separate biographies.

- [Articles index · Desktop · 1440  /articles  (+ /articles/{category})](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-37546)
- [Articles index · Mobile · 390  /articles  (+ /articles/{category})](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-37614)
- [Article page · Desktop · 1440  /articles/{slug}](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-37670)
- [Article page · Mobile · 390  /articles/{slug}](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-37728)
- [Author page · Desktop · 1440  /articles/authors/{slug}](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-37752)
- [Author page · Mobile · 390  /articles/authors/{slug}](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-37774)

## [SEO 07 · Admin: articles system (desktop only)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1389-6607)

**Partial** · Admin `/site/articles`, `/site/categories`, `/site/authors`, `/site/media`. Edit records in the article editor. The other three views summarize usage and link to filtered lists. Independent management and media upload remain open.

- [Admin · Articles list](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1389-5919)
- [Admin · Article editor](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1389-6102)
- [Admin · Categories](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1389-6254)
- [Admin · Authors](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1389-6376)
- [Admin · Media library](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1389-6485)

## [00 · Tarot cards (assets)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1396-5988)

**Shared** · `frontend/src/data/tarot-deck.ts` and the R2 artwork registry.

- [Tarot cards (asset board)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1396-5987)

## [00 · Global components (header, footer, buttons, tools menu)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1457-11851)

**Shared** · Header, footer, tools menu, controls and icons.

- [Button](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1411-8128)
- [Social icons · Simple Icons (iconify) · 20px](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1610-13882)

## [05 · Wellness center · user side (desktop)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1470-17271)

**Exercised** · `/profile`, `/profile/chart`, `/profile/settings`, `/profile/compatibility`, `/psychics`, `/psychics/[slug]` and `/chatroom`.

- [Screen / Desktop / My Space / Overview · v2](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-52672)
- [Screen / Desktop / My Space / My chart · v2](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-52889)
- [Screen / Desktop / My Space / Settings · v2](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-53048)
- [Screen / Desktop / Our Advisors / Browse · v2](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-53111)
- [Screen / Desktop / Our Advisors / Profile / Theo · v2](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-53266)
- [Screen / Desktop / Chats / Ramone · v2](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-53372)
- [Screen / Desktop / My Space / Compatibility · v2](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-53580)

## [00 · Mobile app components (theme: light / dark)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1473-17283)

**Shared** · Theme controls and role-specific tabs.

- [App / Mobile / Tab bar](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1473-17506)
- [Preview / light + dark](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1473-17507)
- [App / Mobile / Advisor tab bar](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1673-13246)

## [05b · Wellness center · mobile app (light + dark mode)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1474-17439)

**Partial** · Same routes as the desktop workspace, plus `/credits` and `/profile/invite`. Installed apps get first-launch preferences on the localized home screen. Three site languages are available. Italian remains open.

- [Screen / Mobile / App / Today](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-55003)
- [Screen / Mobile / App / Advisors](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-55103)
- [Screen / Mobile / App / Advisor profile · Theo](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-55276)
- [Screen / Mobile / App / Chat · Ramone](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-55331)
- [Screen / Mobile / App / My chart](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-55484)
- [Screen / Mobile / App / Me](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-55572)
- [Screen / Mobile / App / Me · Profile & birth details](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-55621)
- [Screen / Mobile / App / Credits · Top up](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-55686)
- [Screen / Mobile / App / First launch · language & look](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1672-13206)
- [Screen / Mobile / App / Invite a friend](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1832-15312)

## [09 · Creator partner program (portal + admin)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1481-11541)

**Mapped** · `/partners`, `/partners/links`, `/partners/earnings`, `/partners/payouts`, `/partners/book` and advisor chat. Admin `/creators`, invite, `/creators/[id]` and `/creators/settings`.

- [Screen / Desktop / Creator / Dashboard](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1482-11499)
- [Screen / Desktop / Creator / Links](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1483-11620)
- [Screen / Desktop / Creator / Earnings](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1483-11864)
- [Screen / Desktop / Creator / Payouts & tax](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1483-12128)
- [Screen / Mobile / Creator / Dashboard](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1484-11981)
- [Screen / Mobile / Creator / Links](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1484-12115)
- [Screen / Mobile / Creator / Payouts & tax](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1484-12282)
- [Screen / Mobile / Creator / Book a reading](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1484-12366)
- [Admin · Creators · List](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1485-12060)
- [Admin · Creators · Invite creator](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1485-12288)
- [Admin · Creators · Creator detail](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1487-12107)
- [Admin · Creators · Program settings](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1488-12153)
- [Screen / Desktop / Advisor / Chat · client is a partner creator](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1488-12488)
- [Screen / Mobile / Creator / Earnings](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1667-14049)

## [01–04 · Front site · mobile (390)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1491-12260)

**Mapped** · Responsive versions of marketing, calculator, support and legal pages above.

- [Screen / Mobile · 390 / Home](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-51208)
- [Screen / Mobile · 390 / About](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-51286)
- [Screen / Mobile · 390 / Reviews](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-51413)
- [Screen / Mobile · 390 / Advisor Integrity Standards](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-51486)
- [Screen / Mobile · 390 / Calculators / Natal Chart Input](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-51537)
- [Screen / Mobile · 390 / Calculators / Natal Chart Results](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-51734)
- [Screen / Mobile · 390 / Calculators / Astrology Input](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-51785)
- [Screen / Mobile · 390 / Calculators / Astrology Results](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1494-13787)
- [Screen / Mobile · 390 / Calculators / Path Of Life Input](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-51952)
- [Screen / Mobile · 390 / FAQ](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-52099)
- [Screen / Mobile · 390 / Contact](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-52175)
- [Screen / Mobile · 390 / Legal / Disclaimer](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-52224)
- [Screen / Mobile · 390 / Legal / Refund policy](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-52363)
- [Screen / Mobile · 390 / Legal / Terms Of Use](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-52477)
- [Screen / Mobile · 390 / Legal / Privacy Policy](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-52574)

## [05c · Overlays (top up, end chat) · desktop + app](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1548-31320)

**Exercised** · Top-up at `/credits` and in `/chatroom`. Chat owns end-session confirmation and rating. Real charges remain untested.

- [Overlay / Desktop / Top up](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1548-31321)
- [Overlay / Desktop / Top up · done](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1548-31382)
- [Overlay / Desktop / End chat · confirm](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1548-31391)
- [Overlay / Desktop / End chat · rate](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1548-31404)
- [Overlay / Mobile / End chat · confirm](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1548-31425)
- [Overlay / Mobile / End chat · rate](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1548-31440)

## [SEO 04b · Tarot birth card calculator  /calculators/tarot-birth-card](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1557-31999)

**Mapped** · `/calculators/tarot-birth-card`, `/tarot-birth-card` and `/tarot-birth-card/[card]`.

- [Tarot birth card · result · Desktop · 1440  /calculators/tarot-birth-card](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-55857)
- [Tarot birth card · result · Mobile · 390  /calculators/tarot-birth-card](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-56005)
- [Tarot birth card · input · Desktop · 1440  /calculators/tarot-birth-card](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-56191)
- [Tarot birth card · input · Mobile · 390  /calculators/tarot-birth-card](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1564-56362)

## [05d · Share my chart (export, send, post to story) · desktop + app](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1712-13302)

**Partial** · `/profile/chart` exports a sign summary. Native share availability depends on device and browser. Review each destination on hardware.

- [Icons / UI (share)](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1712-13303)
- [Share / Story · birth chart](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1712-13345)
- [Overlay / Desktop / Share my chart](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1713-13386)
- [Overlay / Mobile / Share my chart](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1713-13563)

## [Components · Creator links table](https://www.figma.com/design/epPf5w6QoMtfcFuOIdkzEp/staryield?node-id=1751-13697)

**Shared** · Creator link table on `/partners/links`.
