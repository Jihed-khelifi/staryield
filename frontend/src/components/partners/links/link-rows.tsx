"use client";

import { useI18n } from "@/i18n/i18n-provider";
import type { CreatorLinkRow } from "@/lib/api/creators";
import { formatCount, formatMoney } from "@/lib/creators/format";
import { CopyButton, PortalCard } from "@/components/partners/ui";

/** "bio" / "typed in" / the platform, under a link's name. */
function sourceLabel(row: CreatorLinkRow, text: ReturnType<typeof useI18n>["text"]): string {
  if (row.kind === "code") return text("typed in");
  if (row.platform === "bio" || row.kind === "main") return text("bio");
  return row.platform;
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex flex-col-reverse justify-end gap-0.5">
      <dt className="text-[11px] text-theme-text-faint">{label}</dt>
      <dd className="m-0 text-sm font-medium text-theme-text">{value}</dd>
    </div>
  );
}

/** One link: name, source, copy, and what it brought (clicks, sign-ups, paying customers, net sales). */
export function LinkRow({ row }: { row: CreatorLinkRow }) {
  const { text, locale } = useI18n();
  const copyValue = row.kind === "code" ? row.display : row.url;
  return (
    <PortalCard as="li" className="grid gap-3 p-4 lg:grid-cols-[1.4fr_2fr_auto] lg:items-center" data-testid={`link-row-${row.kind}`}>
      <div className="flex items-start justify-between gap-3 lg:contents">
        <div className="grid min-w-0 gap-0.5">
          <p className="truncate text-[15px] font-medium text-theme-text">{row.label}</p>
          <p className="truncate text-xs text-theme-text-faint">{sourceLabel(row, text)}</p>
        </div>
        <CopyButton value={copyValue} className="lg:order-last" testId={`copy-${row.kind}-${row.id ?? "row"}`} />
      </div>
      <dl className="m-0 grid grid-cols-4 gap-2">
        <Stat label={text("clicks")} value={row.clicks === null ? "—" : formatCount(row.clicks, locale)} />
        <Stat label={text("sign-ups")} value={formatCount(row.signups, locale)} />
        <Stat label={text("paying")} value={formatCount(row.paying, locale)} />
        <Stat label={text("sales")} value={formatMoney(row.net_sales_cents, locale).replace(/\.00$/, "")} />
      </dl>
    </PortalCard>
  );
}
