"use client";

import { useI18n } from "@/i18n/i18n-provider";
import type { LedgerStatus, LedgerType, PortalLedgerLine } from "@/lib/api/creators";
import { formatMoney, formatShortDate } from "@/lib/creators/format";
import { Pill, type PillTone } from "@/components/partners/ui";

const TYPE_LABELS: Record<LedgerType, string> = { commission: "commission", bonus: "bonus", reversal: "reversed", adjustment: "adjustment" };
const STATUS_TONES: Record<LedgerStatus, PillTone> = { pending: "pending", approved: "success", paid: "info", reversed: "danger" };
const STATUS_LABELS: Record<Exclude<LedgerStatus, "pending">, string> = { approved: "approved", paid: "paid out", reversed: "reversed" };

export function typeLabel(type: LedgerType): string {
  return TYPE_LABELS[type];
}

/** The pill text of a line: "pending · approves 28 dec", "approved", "paid out", "reversed". */
export function statusText(line: Pick<PortalLedgerLine, "status" | "approve_after">, locale: Parameters<typeof formatShortDate>[1], text: ReturnType<typeof useI18n>["text"]): string {
  if (line.status === "pending")
    return line.approve_after ? text("pending · approves {value0}", { value0: formatShortDate(line.approve_after, locale) }) : text("pending");
  return text(STATUS_LABELS[line.status]);
}

/** "a referral · starter pack"; bonuses and adjustments carry their own description. */
function describe(line: PortalLedgerLine, text: ReturnType<typeof useI18n>["text"]): string {
  if (line.type === "bonus") return line.product ?? text("bonus");
  return line.product ? text("a referral · {value0}", { value0: line.product }) : text("a referral");
}

/** One line of the ledger: never a customer identity, only what the sale was. */
export function LedgerRow({ line }: { line: PortalLedgerLine }) {
  const { text, locale } = useI18n();
  const paid = line.paid_by_customer_cents;
  return (
    <li className="grid gap-1 px-4 py-3" data-testid="ledger-row" data-status={line.status} data-type={line.type}>
      <div className="flex items-baseline justify-between gap-3">
        <p className="flex items-baseline gap-4 text-sm text-theme-text">
          <time dateTime={line.date} className="font-semibold">
            {formatShortDate(line.date, locale)}
          </time>
          <span>{text(TYPE_LABELS[line.type])}</span>
        </p>
        <p className="text-sm font-medium text-theme-text tabular-nums">{formatMoney(line.amount_cents, locale)}</p>
      </div>
      <p className="text-sm text-theme-text">{describe(line, text)}</p>
      <p className="flex flex-wrap items-center gap-2 text-sm text-theme-text-muted">
        <span>{paid === undefined ? text("paid —") : text("paid {value0}", { value0: formatMoney(paid, locale) })}</span>
        <Pill tone={STATUS_TONES[line.status]}>{statusText(line, locale, text)}</Pill>
      </p>
    </li>
  );
}
