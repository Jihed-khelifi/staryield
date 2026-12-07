"use client";

import Link from "next/link";
import { ArrowRight } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import type { CreatorDashboard } from "@/lib/api/creators";
import { legalPath } from "@/lib/creators/legal-links";
import { partnersPath } from "@/lib/creators/routes";
import { CardTitle, PortalCard } from "@/components/partners/ui";

const ROW = "flex min-h-14 items-center justify-between gap-3 py-2.5 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text";

/** "help" (Figma "help links"): the agreement, the brief and the partners mailbox. */
export function HelpCard({ help }: { help: CreatorDashboard["help"] }) {
  const { text, locale } = useI18n();
  return (
    <PortalCard className="grid content-start gap-1" aria-labelledby="help-title" data-testid="help-card">
      <CardTitle id="help-title" className="text-lg">
        {text("help")}
      </CardTitle>
      <ul className="m-0 mt-1 list-none divide-y divide-theme-border border-t border-theme-border p-0">
        <li>
          <Link href={legalPath(locale, "creator-agreement")} className={ROW}>
            <span className="grid">
              <span className="text-[13px] font-semibold text-theme-text">{text("program agreement")}</span>
              <span className="text-[11px] text-theme-text-faint">{text("the terms you accepted, any time")}</span>
            </span>
            <ArrowRight aria-hidden className="size-4 text-theme-text-faint" />
          </Link>
        </li>
        <li>
          <Link href={partnersPath(locale, "brief")} className={ROW}>
            <span className="grid">
              <span className="text-[13px] font-semibold text-theme-text">{text("the creator brief")}</span>
              <span className="text-[11px] text-theme-text-faint">{text("what to say, what not to claim")}</span>
            </span>
            <ArrowRight aria-hidden className="size-4 text-theme-text-faint" />
          </Link>
        </li>
        <li>
          <a href={`mailto:${help.contact_email}`} className={ROW}>
            <span className="grid">
              <span className="text-[13px] font-semibold text-theme-text">{help.contact_email}</span>
              <span className="text-[11px] text-theme-text-faint">{text("we reply within 1–2 days")}</span>
            </span>
            <ArrowRight aria-hidden className="size-4 text-theme-text-faint" />
          </a>
        </li>
      </ul>
    </PortalCard>
  );
}
