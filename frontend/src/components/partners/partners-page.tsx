import type { Locale } from "@/i18n/config";
import type { TranslateCopy } from "@/i18n/translate-copy";
import { getCreatorBrief } from "@/content/partners/brief";
import type { PartnerRoute } from "@/lib/creators/routes";
import { BookPage } from "@/components/partners/book/book-page";
import { BriefPage } from "@/components/partners/brief/brief-page";
import { PartnerDashboard } from "@/components/partners/dashboard/dashboard";
import { EarningsPage } from "@/components/partners/earnings/earnings-page";
import { JoinPage } from "@/components/partners/join/join-page";
import { LinksPage } from "@/components/partners/links/links-page";
import { PayoutsPage } from "@/components/partners/payouts/payouts-page";
import { PortalShell } from "@/components/partners/portal-shell";

/** The page of a `/[lang]/partners/...` route (the screen router decides which one; every page but the invitation sits in the portal shell). */
export function PartnersPage({ route, locale, text }: { route: PartnerRoute | "dashboard"; locale: Locale; text: TranslateCopy }) {
  switch (route) {
    case "dashboard":
      return (
        <PortalShell>
          <PartnerDashboard />
        </PortalShell>
      );
    case "links":
      return (
        <PortalShell>
          <LinksPage />
        </PortalShell>
      );
    case "earnings":
      return (
        <PortalShell>
          <EarningsPage />
        </PortalShell>
      );
    case "payouts":
      return (
        <PortalShell>
          <PayoutsPage />
        </PortalShell>
      );
    case "book":
      return (
        <PortalShell tabs={false}>
          <BookPage />
        </PortalShell>
      );
    case "brief":
      return (
        <PortalShell tabs={false}>
          <BriefPage brief={getCreatorBrief(locale)} locale={locale} labels={{ contents: text("Contents"), updated: text("Last updated"), copy: text("Copy") }} />
        </PortalShell>
      );
    case "join":
      return <JoinPage />;
  }
}

/** The tab title of each partner route (English source copy). */
export const PARTNER_TITLES: Record<PartnerRoute | "dashboard", string> = {
  dashboard: "Partner dashboard",
  links: "Partner links",
  earnings: "Partner earnings",
  payouts: "Partner payouts & tax",
  book: "Book a partner reading",
  brief: "Creator brief",
  join: "Join the partner program",
};
