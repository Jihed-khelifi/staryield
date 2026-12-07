"use client";

import { useI18n } from "@/i18n/i18n-provider";
import type { CreatorDashboard, PayoutHoldReason } from "@/lib/api/creators";
import { formatMoney, formatMoneyWhole, formatShortDate } from "@/lib/creators/format";
import { cn } from "@/lib/utils";
import { Kicker, PortalCard } from "@/components/partners/ui";

const HOLD_REASON_LABELS: Record<PayoutHoldReason, string> = { tax_form: "tax form", bank_details: "bank details", review: "review", account_recently_changed: "recent bank details change" };

/** "tax form, bank details" in the viewer's language. */
export function holdReasonsText(reasons: readonly PayoutHoldReason[], text: ReturnType<typeof useI18n>["text"]): string {
  return reasons.map((reason) => text(HOLD_REASON_LABELS[reason])).join(", ");
}

function Tile({ label, value, note, tone = "default", noteTone = "muted", testId }: { label: string; value: string; note: string; tone?: "default" | "accent"; noteTone?: "muted" | "danger"; testId: string }) {
  return (
    <PortalCard as="div" tone={tone} className="grid content-start gap-1 p-3.5" data-testid={testId}>
      <Kicker>{label}</Kicker>
      <p className="text-2xl text-theme-text lg:text-[28px]">{value}</p>
      <p className={cn("text-[11px] leading-snug", noteTone === "danger" ? "text-theme-danger-text" : "text-theme-text-faint")}>{note}</p>
    </PortalCard>
  );
}

/** Pending, approved, paid out and next payout (Figma "Earnings tiles"). */
export function EarningsTiles({ dashboard }: { dashboard: CreatorDashboard }) {
  const { text, locale } = useI18n();
  const { earnings, next_payout: payout } = dashboard;
  const money = (cents: number) => formatMoney(cents, locale);
  const payoutNote =
    payout.status === "on_hold"
      ? text("on hold: {value0}", { value0: holdReasonsText(payout.hold_reasons, text) })
      : payout.status === "below_minimum"
        ? text("below the {value0} minimum: it rolls over", { value0: formatMoneyWhole(payout.minimum_cents, locale) })
        : text("{value0} is on its way", { value0: money(payout.amount_cents) });
  return (
    <div className="grid grid-cols-2 gap-2.5 lg:grid-cols-4 lg:gap-4" data-testid="earnings-tiles">
      <Tile
        testId="tile-pending"
        label={text("pending")}
        value={money(earnings.pending_cents)}
        note={earnings.first_pending_approves_at ? text("first approves {value0}", { value0: formatShortDate(earnings.first_pending_approves_at, locale) }) : text("nothing waiting for approval")}
      />
      <Tile
        testId="tile-approved"
        tone="accent"
        label={text("approved")}
        value={money(earnings.approved_cents)}
        note={earnings.approved_bonus_cents > 0 ? text("incl. {value0} bonus", { value0: formatMoneyWhole(earnings.approved_bonus_cents, locale) }) : text("ready for your next payout")}
      />
      <Tile testId="tile-paid" label={text("paid out")} value={money(earnings.paid_cents)} note={earnings.paid_cents > 0 ? text("sent to your bank so far") : text("no payouts yet")} />
      <Tile
        testId="tile-next-payout"
        label={text("next payout")}
        value={formatShortDate(payout.date, locale)}
        note={payoutNote}
        noteTone={payout.status === "on_hold" ? "danger" : "muted"}
      />
    </div>
  );
}
