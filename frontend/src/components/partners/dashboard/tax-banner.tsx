"use client";

import Link from "next/link";

import { useI18n } from "@/i18n/i18n-provider";
import type { CreatorDashboard } from "@/lib/api/creators";
import { formatMoney, formatShortDate } from "@/lib/creators/format";
import { partnersPath } from "@/lib/creators/routes";
import { Notice } from "@/components/partners/ui";

/** The form name people recognise: "W-8BEN" / "W-9". */
export const TAX_FORM_NAME = { w9: "W-9", w8ben: "W-8BEN" } as const;

/** Whether the tax form still blocks payouts (missing or rejected; submitted and approved forms do not). */
export function taxFormBlocks(tax: CreatorDashboard["tax"]): boolean {
  return tax.status === "missing" || tax.status === "rejected";
}

/**
 * "no payouts until your tax form is on file" (Figma "Banner / tax form missing"): the whole banner links to the upload.
 * Shown on every portal page while the form is missing or rejected.
 */
export function TaxBanner({ dashboard, detail = "short" }: { dashboard: CreatorDashboard; detail?: "short" | "long" }) {
  const { text, locale } = useI18n();
  const { tax, next_payout: payout } = dashboard;
  if (!taxFormBlocks(tax)) return null;
  const form = TAX_FORM_NAME[tax.required_kind];
  const rejected = tax.status === "rejected";
  const waiting = formatMoney(payout.amount_cents, locale);
  const date = formatShortDate(payout.date, locale);
  return (
    <Notice
      tone="warning"
      role="status"
      title={rejected ? text("your tax form was not accepted: upload a new one") : text("no payouts until your tax form is on file")}
      className="relative"
    >
      <p className="text-xs leading-[1.55] font-light text-theme-text-muted">
        {rejected && tax.reject_reason ? `${tax.reject_reason} ` : null}
        {payout.amount_cents > 0
          ? text("{value0} is approved and waiting for {value1}.", { value0: waiting, value1: date })
          : text("upload your {value0} before {value1} to get your next payout.", { value0: form, value1: date })}
        {detail === "long" && tax.reminder_dates.length > 0
          ? ` ${text("we'll remind you by email on {value0}.", { value0: tax.reminder_dates.map((d) => formatShortDate(d, locale)).join(` ${text("and")} `) })}`
          : null}
      </p>
      <Link
        href={`${partnersPath(locale, "payouts")}#tax-form`}
        className="text-[13px] font-medium text-theme-accent-strong underline decoration-1 underline-offset-2 after:absolute after:inset-0 after:content-[''] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text"
      >
        {text("upload my {value0}", { value0: form })} →
      </Link>
    </Notice>
  );
}
