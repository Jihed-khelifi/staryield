"use client";
import { useEffect } from "react";
import Link from "next/link";
import dynamic from "next/dynamic";
import { useRouter } from "next/navigation";
import { CompatibilityTab } from "./compatibility-tab";
import { useI18n } from "@/i18n/i18n-provider";
import { SiteHeader, MobileNavigation } from "@/components/layout/site-header";
import { useSession } from "@/lib/auth/session-provider";
import { useMediaQuery } from "@/lib/use-media-query";
import { loginUrl } from "@/lib/navigation";
import { PsychicOverview } from "@/components/psychic/psychic-overview";
// FE-CALC: the client overview and chart tab live in their own modules.
import { Overview, PersonalBand, useMyHoroscope } from "@/components/account/overview/overview";
import { ChartTab } from "@/components/account/chart/chart-tab";
import { AccountSettings, SharedAccountSettings } from "@/components/account/settings/account-settings";
import { PsychicSettings } from "@/components/psychic/settings/psychic-settings"; // advisor settings
// growth: referrals — the invite link and counters, shared by the overview card and the invite page.
import { ReferralProvider } from "@/lib/referrals/referral-provider";
import { accountViewNeedsReferrals, referralProgramOf } from "@/lib/referral";
import { useSiteConfig } from "@/lib/site-config/site-config-provider";
import { InvitePage } from "@/components/referrals/invite-page";

export type AccountView = "overview" | "compatibility" | "chart" | "settings" | "analytics" | "invite";

// Chart.js is only needed on the advisor analytics view.
const PsychicAnalyticsView = dynamic(() => import("@/components/analytics/psychic-analytics").then((m) => m.PsychicAnalyticsView), {
  ssr: false,
  loading: () => <AnalyticsLoading />,
});

function AnalyticsLoading() {
  const { text } = useI18n();
  return (
    <p className="py-12 text-center text-sm" role="status">
      {text("Loading your analytics…")}
    </p>
  );
}

export function Account({ view }: { view: AccountView }) {
  const { text, locale } = useI18n();
  const router = useRouter();
  const { status, user } = useSession();
  const { config } = useSiteConfig();

  useEffect(() => {
    if (status === "anonymous") router.replace(loginUrl(locale));
  }, [status, locale, router]);

  // Analytics are for advisors only; inviting friends is for clients only.
  useEffect(() => {
    if (view === "analytics" && user && user.role !== "psychic") router.replace(`/${locale}/profile`);
    if ((view === "invite" || view === "compatibility") && user && user.role !== "client") router.replace(`/${locale}/profile`);
  }, [view, user, locale, router]);

  const showBand = useMediaQuery("(min-width: 1024px)");
  const horoscope = useMyHoroscope(view === "overview" || view === "compatibility" || showBand ? user : null);

  if (!user) {
    return (
      <div className="dashboard-page">
        <SiteHeader />
        <p className="py-24 text-center text-sm" role="status">
          {text("Loading your profile…")}
        </p>
        <MobileNavigation />
      </div>
    );
  }

  const name = user.profile.nickname || user.display_name;
  const tabs = user.role === "psychic"
    ? ["overview", "analytics", "settings"] as const
    : ["overview", "chart", "compatibility", "settings"] as const;

  return (
    <div className="dashboard-page">
      <SiteHeader />
      <div className="account-wrap mx-auto max-w-[1280px]" data-role={user.role}>
        {user.role === "client" && <PersonalBand name={name} reading={horoscope.data} overview={view === "overview"} />}
        <nav className="account-tabs mb-6 flex flex-wrap gap-x-5 gap-y-1" aria-label={text("My Space")}>
          {tabs.map((id) => (
            <Link key={id} href={`/${locale}/profile${id === "overview" ? "" : "/" + id}`}
              aria-current={view === id ? "page" : undefined}
              className="flex min-h-11 items-center border-b-2 border-transparent text-[15px] text-theme-text-muted aria-[current]:border-theme-amber aria-[current]:font-semibold aria-[current]:text-theme-text">
              {text(TAB_LABELS[id])}
            </Link>
          ))}
        </nav>
        <main className={`account-main account-${view}`}>
          <ReferralProvider enabled={accountViewNeedsReferrals(view, user.role, referralProgramOf(config))}>
            {view === "overview" ? (
              user.role === "psychic" ? (
                <PsychicOverview />
              ) : (
                <Overview user={user} horoscope={horoscope} />
              )
            ) : view === "analytics" ? (
              user.role === "psychic" ? <PsychicAnalyticsView /> : null
            ) : view === "settings" ? (
              user.role === "psychic" ? <PsychicSettings SharedProvider={SharedAccountSettings} /> : <AccountSettings />
            ) : view === "invite" ? (
              user.role === "client" ? <InvitePage /> : null
            ) : view === "compatibility" ? (
              user.role === "client" ? <CompatibilityTab horoscope={horoscope} /> : null
            ) : (
              <ChartTab name={name} user={user} />
            )}
          </ReferralProvider>
        </main>
      </div>
      <MobileNavigation />
    </div>
  );
}

const TAB_LABELS: Record<AccountView, string> = {
  overview: "Overview",
  chart: "My chart",
  analytics: "Analytics",
  compatibility: "Compatibility",
  invite: "Invite friends",
  settings: "Settings",
};
