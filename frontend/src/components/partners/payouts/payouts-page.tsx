"use client";

import { useI18n } from "@/i18n/i18n-provider";
import { creatorsApi, type PayoutMethod, type PortalNextPayout, type PortalPayout } from "@/lib/api/creators";
import { formatLongDate, formatMoney, formatMoneyWhole, formatShortDate } from "@/lib/creators/format";
import { useCreatorDashboard, useCreatorUpdates } from "@/lib/creators/portal-provider";
import { useAsync } from "@/lib/use-async";
import { ErrorState } from "@/components/feedback/error-state";
import { TaxBanner } from "@/components/partners/dashboard/tax-banner";
import { holdReasonsText } from "@/components/partners/dashboard/earnings-tiles";
import { BankDetailsCard } from "@/components/partners/payouts/bank-details-card";
import { TaxFormCard } from "@/components/partners/payouts/tax-form-card";
import { CardTitle, PageHeading, Pill, PortalCard, Shimmer, type PillTone } from "@/components/partners/ui";

const METHOD_LABELS: Record<PayoutMethod, string> = { ach: "ACH transfer", international_wire: "international wire", manual: "manual transfer" };
const PAYOUT_STATUS: Record<PortalPayout["status"], { tone: PillTone; label: string }> = {
  submitted: { tone: "pending", label: "on its way" },
  paid: { tone: "success", label: "paid" },
  failed: { tone: "danger", label: "failed" },
};

function NextPayoutCard({ payout }: { payout: PortalNextPayout }) {
  const { text, locale } = useI18n();
  const abroad = payout.target_currency !== payout.currency;
  return (
    <PortalCard className="grid content-start gap-2" aria-labelledby="next-payout-title" data-testid="next-payout-card">
      <CardTitle id="next-payout-title" className="text-2xl">
        {text("next payout")}
      </CardTitle>
      <p className="text-[28px] text-theme-text">
        {formatLongDate(payout.date, locale)} · {formatMoney(payout.amount_cents, locale)}
      </p>
      {abroad && payout.estimated_target_cents !== undefined ? (
        <p className="text-sm text-theme-text-muted">{text("about {value0} in {value1}", { value0: formatMoney(payout.estimated_target_cents, locale, payout.target_currency), value1: payout.target_currency })}</p>
      ) : null}
      {payout.method ? <p className="text-xs text-theme-text-faint">{text(METHOD_LABELS[payout.method])}{abroad ? ` · ${text("a 1% conversion fee applies")}` : ""}</p> : null}
      <div className="flex flex-wrap items-center gap-2">
        {payout.status === "on_hold" ? (
          <Pill tone="danger" data-testid="next-payout-hold">{text("on hold: {value0}", { value0: holdReasonsText(payout.hold_reasons, text) })}</Pill>
        ) : payout.status === "below_minimum" ? (
          <Pill tone="neutral">{text("below the {value0} minimum: it rolls over", { value0: formatMoneyWhole(payout.minimum_cents, locale) })}</Pill>
        ) : (
          <Pill tone="success">{text("scheduled")}</Pill>
        )}
      </div>
    </PortalCard>
  );
}

function PayoutHistory({ items }: { items: PortalPayout[] }) {
  const { text, locale } = useI18n();
  if (items.length === 0)
    return (
      <p className="text-sm text-theme-text-faint italic" data-testid="payouts-empty">
        {text("no past payouts yet.")}
      </p>
    );
  return (
    <ul className="m-0 list-none divide-y divide-theme-border border-t border-theme-border p-0" data-testid="payout-history">
      {items.map((p) => {
        const status = PAYOUT_STATUS[p.status];
        return (
          <li key={p.id} className="flex flex-wrap items-center justify-between gap-2 py-3">
            <span className="grid">
              <span className="text-sm font-semibold text-theme-text">
                {p.period} · {formatMoney(p.amount_cents, locale, p.target_currency)}
              </span>
              <span className="text-xs text-theme-text-faint">
                {p.paid_at ? text("paid {value0}", { value0: formatShortDate(p.paid_at, locale) }) : formatShortDate(p.date, locale)} · {p.method}
              </span>
            </span>
            <Pill tone={status.tone}>{text(status.label)}</Pill>
          </li>
        );
      })}
    </ul>
  );
}

function HowPayoutsWork({ minimum }: { minimum: number }) {
  const { text, locale } = useI18n();
  const rows: [string, string][] = [
    [text("payout day"), text("once a month, for everything approved and unpaid")],
    [text("minimum"), text("{value0} for you · below that it rolls over", { value0: formatMoneyWhole(minimum, locale) })],
    [text("method"), text("ACH in the US, international wire elsewhere")],
    [text("fees"), text("free in the US · 1% currency conversion abroad")],
    [text("what counts"), text("approved commission and bonuses. pending lines wait for approval in case of refunds")],
  ];
  return (
    <PortalCard className="grid gap-2" aria-labelledby="how-title" data-testid="how-payouts-work">
      <CardTitle id="how-title" className="text-xl">
        {text("how payouts work")}
      </CardTitle>
      <dl className="m-0 divide-y divide-theme-border border-t border-theme-border">
        {rows.map(([term, detail]) => (
          <div key={term} className="grid gap-0.5 py-2.5 sm:grid-cols-[160px_1fr] sm:gap-4">
            <dt className="text-sm font-semibold text-theme-text">{term}</dt>
            <dd className="m-0 text-sm text-theme-text-muted">{detail}</dd>
          </div>
        ))}
      </dl>
    </PortalCard>
  );
}

/** `/partners/payouts` (Figma 1484:12282 phone, 1483:12128 desktop): tax form, bank details, the next payout and the history. */
export function PayoutsPage() {
  const { text } = useI18n();
  const dashboard = useCreatorDashboard();
  const payouts = useAsync((signal) => creatorsApi.payouts(signal), []);
  useCreatorUpdates(["payout"], payouts.reload);
  return (
    <>
      <PageHeading
        kicker={text("payouts & tax")}
        title={text("get paid in your own currency")}
        intro={text("we pay once a month through Mercury. US creators get a free ACH transfer. everyone else gets an international wire in their local currency, so your bank doesn't eat fees.")}
      />
      <TaxBanner dashboard={dashboard} detail="long" />
      <div className="grid items-start gap-[18px] lg:grid-cols-2 lg:gap-6">
        <TaxFormCard tax={dashboard.tax} />
        <BankDetailsCard />
      </div>
      <div className="grid items-start gap-[18px] lg:grid-cols-2 lg:gap-6">
        {payouts.data ? <NextPayoutCard payout={payouts.data.next} /> : <NextPayoutCard payout={dashboard.next_payout} />}
        <PortalCard className="grid content-start gap-2" aria-labelledby="history-title" data-testid="payout-history-card">
          <CardTitle id="history-title" className="text-2xl">
            {text("payout history")}
          </CardTitle>
          {payouts.error && !payouts.data ? (
            <ErrorState error={payouts.error} onRetry={payouts.reload} compact title={text("Your payouts could not be loaded.")} />
          ) : !payouts.data ? (
            <div role="status" aria-busy="true" className="grid gap-2">
              <p className="sr-only">{text("Loading your payouts…")}</p>
              <Shimmer className="h-12" />
              <Shimmer className="h-12" />
            </div>
          ) : (
            <PayoutHistory items={payouts.data.items} />
          )}
        </PortalCard>
      </div>
      <HowPayoutsWork minimum={dashboard.next_payout.minimum_cents} />
    </>
  );
}
