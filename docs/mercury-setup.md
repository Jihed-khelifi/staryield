# Setting up Mercury for creator payouts

How an operator connects the creator program to Mercury (checked against Mercury's and Railway's documentation in
December 2026). The technical contract is `creator-program.md` §9 and §14.

What the API does once it is set up:

* **US creators (ACH):** on payout day the API creates the creator as a Mercury recipient the first time (their name,
  e-mail address and bank details; Mercury e-mails them when a payment is sent) and sends the ACH transfer at once.
  No approval step.
* **Creators abroad (international wire):** an admin creates the recipient once in Mercury's dashboard and links it
  in the console. Each month the API *requests* the wire, and someone approves it in Mercury's dashboard.
* Payouts are created on the payout day (Italy time), then checked every hour until Mercury reports them sent or
  failed. There is no webhook to configure.

## Before you start

1. **Ask Mercury support** (their documentation does not say):
   * whether sending payments through the API needs a paid plan (Mercury lists Plus at $29.90/month and Pro at
     $299/month; ACH transfers are free on every plan);
   * how a wire to a recipient set up in a non-USD currency is converted when the API requests it in USD (the API
     takes no currency). Mercury charges 1% FX on non-USD wires;
   * whether recipients need anything beyond name, e-mail and bank details for ACH.
2. **Two Mercury users with send-money permission.** An international wire requested through the API must be
   approved by a user *other than* the one who created the API token.
3. **Railway Pro** for the API service (static outbound IPs need it, see step 1 below).

## 1. Give the API a fixed outbound address (Railway)

Mercury only accepts a token that can send money from addresses you allowlist.

1. Railway → the API service → **Settings** → **Networking** → toggle **Enable Static IPs**.
2. **Redeploy** the service (outbound traffic uses the new addresses only after a redeploy).
3. Note the IPv4 address(es) shown. Railway may share them with other customers: the token stays the real secret.

## 2. Create the API tokens (Mercury)

In Mercury: click your organization (top left) → **All Settings** → **Tokens** → **Create an API Token**. Only
admins, or users an admin allowed, can create tokens.

1. **Payout token**: type **Read and Write**, with the Railway addresses from step 1 in its IP whitelist. Copy the
   whole token, starting `secret-token:mercury_production_`.
2. **Lookup token** (optional, recommended): type **Read Only** (no whitelist), kept on your own computer to look up
   ids in steps 3 and 6. Never put it in Railway.

Mercury deletes a token that is not used for 45 days and downgrades one that does not use its write access for 45
days; it e-mails the account's admins 7 days before. In a month without any US payout, expect that e-mail: if the
payout token is deleted or downgraded, create a new one (step 2.1) and replace it in Railway.

## 3. Find the account id

With the lookup token, from a terminal:

```bash
curl -s -H "Authorization: Bearer secret-token:mercury_production_YOUR_LOOKUP_TOKEN" https://api.mercury.com/api/v1/accounts
```

Each account in the answer has an `id` (a UUID) and a `name`: take the id of the checking account payouts leave from.

## 4. Configure the API (Railway variables)

On the API service, set these, then redeploy:

| Variable | Value |
|---|---|
| `STARYIELD_MERCURY_API_TOKEN` | the payout token from step 2.1 (secret) |
| `STARYIELD_MERCURY_ACCOUNT_ID` | the account id from step 3 |

Both must be set together or the API refuses to start. Leave `STARYIELD_MERCURY_BASE_URL` unset: in production it
may only point at `https://api.mercury.com`. Until both are set, payouts wait with the check "Payout provider
available" failing.

## 5. Program settings (admin console)

Growth → Creators → **Program settings**:

* **Payout provider**: Mercury (Manual means an admin pays by hand and records it with Mark paid);
* **Payout day of the month** (1–28, Italy time), **Minimum payout, US** ($20) and **Minimum payout, abroad** ($50).

## 6. Creators abroad: link their Mercury recipient

For each creator paid by international wire (the creator page shows "Mercury recipient: Required, not linked"):

1. Creator page → **Payout account** → **View details** (needs your second factor and a reason) to see the bank
   details the creator entered.
2. In Mercury's dashboard, add the recipient with those international wire details, in the creator's currency.
3. Find the recipient's id with the lookup token:

   ```bash
   curl -s -H "Authorization: Bearer secret-token:mercury_production_YOUR_LOOKUP_TOKEN" https://api.mercury.com/api/v1/recipients
   ```

   The recipient you added has an `id` next to its `name`.
4. Back on the creator page: **Link Mercury recipient** → paste it as **Recipient id** → **Link recipient** (needs your
   second factor).

If the creator later changes their bank details, payouts are held for 72 hours and the recipient has to be set up and
linked again.

## 7. Each month

* **US creators:** nothing to do; the transfer is sent and its status followed automatically.
* **Creators abroad:** each wire waits as "pending approval" in Mercury's dashboard. The second user approves it.
* **Withdrawals → Creator payouts** in the console lists every payout. A failed one can be retried (a new transfer)
  or cancelled; a payout Mercury may already have accepted cannot be cancelled or marked paid until Mercury answers.

## 8. First run

1. Optional dry run: Mercury has a sandbox (sign up at sandbox.mercury.com; its tokens only work there). On a
   **non-production** deployment, set `STARYIELD_MERCURY_BASE_URL=https://api-sandbox.mercury.com/api/v1` with a
   sandbox token and account id.
2. In production, pay one US creator with **Pay now** on their page, and check in Mercury that the recipient and the
   transfer look right before the first payout day.
