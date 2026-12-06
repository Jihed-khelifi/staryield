"use client";

import { useI18n } from "@/i18n/i18n-provider";
import { useCreatorDashboard, useCreatorPortal } from "@/lib/creators/portal-provider";
import { Kicker } from "@/components/partners/ui";
import { CreditsCard } from "@/components/partners/dashboard/credits-card";
import { EarningsTiles } from "@/components/partners/dashboard/earnings-tiles";
import { FunnelCard } from "@/components/partners/dashboard/funnel-card";
import { HelpCard } from "@/components/partners/dashboard/help-card";
import { LinkCodeCard } from "@/components/partners/dashboard/link-code-card";
import { MilestoneCard } from "@/components/partners/dashboard/milestone-card";
import { TaxBanner } from "@/components/partners/dashboard/tax-banner";
import { WelcomeCard } from "@/components/partners/dashboard/welcome-card";

/**
 * `/partners` (Figma 1484:11981 phone, 1482:11499 desktop): everything from one dashboard request. Phone: one column
 * in the design's order; desktop: welcome + link side by side, then the funnel, tiles, bonus bar, credits and help.
 */
export function PartnerDashboard() {
  const { text } = useI18n();
  const dashboard = useCreatorDashboard();
  const { range, setRange, loading } = useCreatorPortal();
  return (
    <>
      <Kicker className="max-lg:hidden">{text("partner dashboard · times in Italy time")}</Kicker>
      <TaxBanner dashboard={dashboard} />
      <div className="grid gap-[18px] lg:grid-cols-[1.75fr_1fr] lg:gap-6">
        <WelcomeCard dashboard={dashboard} />
        <LinkCodeCard link={dashboard.link} />
      </div>
      <FunnelCard funnel={dashboard.funnel} range={range} onRange={setRange} refreshing={loading} />
      <EarningsTiles dashboard={dashboard} />
      <MilestoneCard milestone={dashboard.milestone} />
      <div className="grid gap-[18px] lg:grid-cols-[1.75fr_1fr] lg:gap-6">
        <CreditsCard credits={dashboard.credits} />
        <HelpCard help={dashboard.help} />
      </div>
    </>
  );
}
