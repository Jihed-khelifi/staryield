"use client";

import * as React from "react";
import Link from "next/link";
import { ArrowRight } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import { creatorsApi, LEDGER_TYPES, type LedgerType } from "@/lib/api/creators";
import { formatMoney, formatMoneyWhole, formatShortDate } from "@/lib/creators/format";
import { useCreatorDashboard, useCreatorUpdates } from "@/lib/creators/portal-provider";
import { partnersPath } from "@/lib/creators/routes";
import { usePagedList } from "@/lib/use-paged-list";
import { ErrorState } from "@/components/feedback/error-state";
import { TaxBanner } from "@/components/partners/dashboard/tax-banner";
import { holdReasonsText } from "@/components/partners/dashboard/earnings-tiles";
import { LedgerRow, typeLabel } from "@/components/partners/earnings/ledger-list";
import { Button } from "@/components/ui/button";
import { CardTitle, ChoicePill, Kicker, PageHeading, Pill, PortalCard, Shimmer } from "@/components/partners/ui";

const PAGE_SIZE = 20;
type Filter = "all" | LedgerType;

function SummaryTile({ label, value, note, tone = "default", testId }: { label: string; value: string; note: string; tone?: "default" | "accent"; testId: string }) {
  return (
    <PortalCard as="div" tone={tone} className="grid content-start gap-1 p-3.5" data-testid={testId}>
      <Kicker>{label}</Kicker>
      <p className="text-2xl text-theme-text lg:text-[28px]">{value}</p>
      <p className="text-[11px] leading-snug text-theme-text-faint">{note}</p>
    </PortalCard>
  );
}

/** `/partners/earnings` (Figma 1667:14049): totals, the ledger line by line, milestones and the next payout. */
export function EarningsPage() {
  const { text, locale } = useI18n();
  const dashboard = useCreatorDashboard();
  const [filter, setFilter] = React.useState<Filter>("all");
  const list = usePagedList((cursor, signal) => creatorsApi.ledger({ type: filter === "all" ? undefined : filter, cursor, limit: PAGE_SIZE }, signal), [filter]);
  useCreatorUpdates(["ledger", "payout"], list.reset);
  const { earnings, terms, next_payout: payout, milestone } = dashboard;
  const money = (cents: number) => formatMoney(cents, locale);
  const lines = list.accumulated;
  const firstLoad = list.loading && lines.length === 0;
  const empty = !list.loading && !list.error && lines.length === 0;
  const commission = earnings.approved_cents - earnings.approved_bonus_cents;

  return (
    <>
      <PageHeading
        kicker={text("earnings")}
        title={text("every dollar, line by line")}
        intro={text("commission is {value0}% of what your referrals actually paid. each line waits {value1} days, then it's approved. we only show totals, never who your customers are.", {
          value0: terms.commission_percent,
          value1: terms.approval_delay_days,
        })}
      />
      <TaxBanner dashboard={dashboard} />
      <div className="grid grid-cols-2 gap-2.5 lg:grid-cols-4 lg:gap-4" data-testid="earnings-summary">
        <SummaryTile
          testId="summary-pending"
          label={text("pending")}
          value={money(earnings.pending_cents)}
          note={text("approves over the next {value0} days", { value0: terms.approval_delay_days })}
        />
        <SummaryTile
          testId="summary-approved"
          tone="accent"
          label={text("approved, unpaid")}
          value={money(earnings.approved_cents)}
          note={text("commission {value0} + bonus {value1}", { value0: money(commission), value1: money(earnings.approved_bonus_cents) })}
        />
        <SummaryTile testId="summary-paid" label={text("paid out")} value={money(earnings.paid_cents)} note={earnings.paid_cents > 0 ? text("sent to your bank so far") : text("no payouts yet")} />
        <SummaryTile testId="summary-lifetime" label={text("lifetime")} value={money(earnings.lifetime_cents)} note={text("pending + approved + paid")} />
      </div>

      <section aria-labelledby="ledger-title" className="grid gap-3" data-testid="ledger">
        <CardTitle id="ledger-title">{text("ledger")}</CardTitle>
        <div role="group" aria-label={text("Filter the ledger")} className="flex flex-wrap gap-2">
          <ChoicePill selected={filter === "all"} onClick={() => setFilter("all")} data-testid="ledger-filter-all">
            {text("all")}
          </ChoicePill>
          {LEDGER_TYPES.map((type) => (
            <ChoicePill key={type} selected={filter === type} onClick={() => setFilter(type)} data-testid={`ledger-filter-${type}`}>
              {text(typeLabel(type))}
            </ChoicePill>
          ))}
        </div>
        {firstLoad ? (
          <div role="status" aria-busy="true" className="grid gap-2" data-testid="ledger-loading">
            <p className="sr-only">{text("Loading your earnings…")}</p>
            <Shimmer className="h-20" />
            <Shimmer className="h-20" />
            <Shimmer className="h-20" />
          </div>
        ) : null}
        {list.error && lines.length === 0 ? <ErrorState error={list.error} onRetry={list.reload} compact title={text("Your earnings could not be loaded.")} /> : null}
        {empty ? (
          <PortalCard as="div" className="text-center text-sm text-theme-text-muted" data-testid="ledger-empty">
            {filter === "all" ? text("No earnings yet. They appear here as soon as someone you referred buys credits.") : text("No lines of this kind.")}
          </PortalCard>
        ) : null}
        {lines.length > 0 ? (
          <PortalCard as="div" className="overflow-hidden p-0">
            <ul className="m-0 list-none divide-y divide-theme-border p-0" aria-busy={list.loading}>
              {lines.map((line) => (
                <LedgerRow key={line.id} line={line} />
              ))}
            </ul>
          </PortalCard>
        ) : null}
        {lines.length > 0 ? (
          <div className="grid justify-items-center gap-2">
            {list.error ? <ErrorState error={list.error} onRetry={list.reload} compact /> : null}
            {list.hasNext ? (
              <Button type="button" variant="outlined" size="m" onClick={list.next} disabled={list.loading} data-testid="ledger-more">
                {list.loading ? text("Loading…") : text("Load more")}
              </Button>
            ) : null}
            <p className="text-xs text-theme-text-faint italic" data-testid="ledger-count">
              {text("showing {value0} lines · free minutes, the launch offer and promo credits never earn commission.", { value0: lines.length })}
            </p>
          </div>
        ) : null}
      </section>

      <div className="grid items-start gap-[18px] lg:grid-cols-2 lg:gap-6">
        <PortalCard className="grid gap-2" aria-labelledby="milestones-title" data-testid="milestones">
          <CardTitle id="milestones-title" className="text-2xl">
            {text("milestones")}
          </CardTitle>
          <ul className="m-0 list-none divide-y divide-theme-border border-t border-theme-border p-0">
            {milestone.all.map((m) => {
              const reached = Boolean(m.awarded_at);
              const next = milestone.next?.threshold_cents === m.threshold_cents;
              return (
                <li key={m.threshold_cents} className="flex items-center justify-between gap-3 py-3">
                  <span className="grid">
                    <span className="text-sm font-semibold text-theme-text">{text("{value0} in approved sales", { value0: formatMoneyWhole(m.threshold_cents, locale) })}</span>
                    <span className="text-xs text-theme-text-faint">
                      {m.features_creator ? text("{value0} bonus + featured creator", { value0: formatMoneyWhole(m.bonus_cents, locale) }) : text("{value0} bonus", { value0: formatMoneyWhole(m.bonus_cents, locale) })}
                    </span>
                  </span>
                  {reached && m.awarded_at ? (
                    <Pill tone="success">{text("reached {value0}", { value0: formatShortDate(m.awarded_at, locale) })}</Pill>
                  ) : next && milestone.next ? (
                    <Pill tone="pending">{text("{value0} to go", { value0: formatMoneyWhole(milestone.next.remaining_cents, locale) })}</Pill>
                  ) : (
                    <Pill tone="neutral">{text("locked")}</Pill>
                  )}
                </li>
              );
            })}
          </ul>
        </PortalCard>

        <PortalCard className="grid gap-2" aria-labelledby="payout-title" data-testid="payout-summary">
          <CardTitle id="payout-title" className="text-2xl">
            {text("payouts")}
          </CardTitle>
          <p className="text-sm leading-[1.55] font-light text-theme-text-muted">
            {text("payouts go out once a month for everything approved and unpaid. your minimum is {value0}; below that, it rolls over to next month.", {
              value0: formatMoneyWhole(payout.minimum_cents, locale),
            })}
          </p>
          <div className="grid gap-1.5 border-t border-theme-border pt-3">
            <p className="text-sm font-semibold text-theme-text">
              {formatShortDate(payout.date, locale)} · {money(payout.amount_cents)}
              {payout.estimated_target_cents !== undefined && payout.target_currency !== payout.currency
                ? ` → ${text("about {value0}", { value0: formatMoney(payout.estimated_target_cents, locale, payout.target_currency) })}`
                : ""}
            </p>
            {payout.status === "on_hold" ? <Pill tone="danger" className="justify-self-start">{text("on hold: {value0}", { value0: holdReasonsText(payout.hold_reasons, text) })}</Pill> : null}
          </div>
          <Link href={partnersPath(locale, "payouts")} className="inline-flex min-h-9 items-center gap-1 text-[13px] font-medium text-theme-accent-strong focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text">
            {text("payouts & tax")}
            <ArrowRight aria-hidden className="size-3.5" />
          </Link>
        </PortalCard>
      </div>
    </>
  );
}
