"use client";

/**
 * The frame of every partner portal page (Figma 1481:11541): the creator header, the phone tab bar, the page body and
 * the portal's state. It owns the guard (signed-out visitors are sent to sign in; accounts that are not partners get a
 * friendly explanation) and mounts the portal provider, so pages below it can assume a loaded dashboard.
 */
import * as React from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { ArrowLeftRight, DollarSign, Sparkles, TrendingUp, type LucideIcon } from "lucide-react";

import { COMPANY } from "@/config/company";
import { useI18n } from "@/i18n/i18n-provider";
import { toApiError } from "@/lib/api/errors";
import { formatMoney, formatShortDate } from "@/lib/creators/format";
import { CreatorPortalProvider, useCreatorPortal } from "@/lib/creators/portal-provider";
import { navPath, PORTAL_NAV, partnersPath, type PortalNavId } from "@/lib/creators/routes";
import { useSession } from "@/lib/auth/session-provider";
import { loginUrl } from "@/lib/navigation";
import { useVisualViewport } from "@/lib/use-visual-viewport";
import { cn } from "@/lib/utils";
import { ErrorState } from "@/components/feedback/error-state";
import { CreatorHeader, CreatorPayoutPill, HeaderAvatar, type CreatorNavItem } from "@/components/layout/header/creator-header";
import { SiteFooter } from "@/components/layout/site-footer";
import { Button } from "@/components/ui/button";
import { PortalCard, Shimmer } from "@/components/partners/ui";

const NAV_LABELS: Record<PortalNavId, string> = {
  dashboard: "Dashboard",
  links: "Links",
  earnings: "Earnings",
  payouts: "Payouts & tax",
};
const TAB_LABELS: Record<PortalNavId, string> = { dashboard: "dashboard", links: "links", earnings: "earnings", payouts: "payouts" };
const TAB_ICONS: Record<PortalNavId, LucideIcon> = { dashboard: Sparkles, links: TrendingUp, earnings: DollarSign, payouts: ArrowLeftRight };

/** The page chrome around any state of the portal (also used before the dashboard is known). */
function PortalFrame({ children, tabs, account }: { children: React.ReactNode; tabs: boolean; account?: React.ReactNode }) {
  const { text, locale } = useI18n();
  const items: CreatorNavItem[] = PORTAL_NAV.map((id) => ({ id, label: text(NAV_LABELS[id]), href: navPath(locale, id) }));
  return (
    <div className="flex min-h-dvh flex-col bg-theme-bg" data-testid="partner-portal">
      <CreatorHeader items={items} homeHref={partnersPath(locale)} account={account} phoneNav="none" />
      <main
        id="partner-main"
        className={cn(
          "mx-auto flex w-full max-w-[1328px] flex-1 flex-col gap-5 px-5 pt-5 pb-8 lg:px-14 lg:pt-10 lg:pb-16",
          // Room for the phone tab bar and the home indicator.
          tabs && "max-lg:pb-[calc(88px+env(safe-area-inset-bottom))]",
        )}
      >
        {children}
      </main>
      {tabs ? <PartnerTabBar /> : null}
      <div className="max-lg:hidden">
        <SiteFooter />
      </div>
    </div>
  );
}

/** The phone tab bar (Figma "Partner tab bar" 1484:12102): hidden on desktop and while the keyboard is open. */
function PartnerTabBar() {
  const { text, locale } = useI18n();
  const pathname = usePathname();
  const current = [...PORTAL_NAV]
    .filter((id) => {
      const href = navPath(locale, id);
      return pathname === href || pathname.startsWith(`${href}/`);
    })
    .sort((a, b) => navPath(locale, b).length - navPath(locale, a).length)[0];
  return (
    <nav
      aria-label={text("Partner navigation")}
      className="fixed inset-x-0 bottom-0 z-30 flex border-t border-theme-border bg-theme-surface px-2 pt-2 pb-[max(20px,env(safe-area-inset-bottom))] lg:hidden [html[data-keyboard=open]_&]:hidden"
      data-testid="partner-tabbar"
    >
      {PORTAL_NAV.map((id) => {
        const Icon = TAB_ICONS[id];
        const active = id === current;
        return (
          <Link
            key={id}
            href={navPath(locale, id)}
            aria-current={active ? "page" : undefined}
            className={cn(
              "flex min-h-14 flex-1 flex-col items-center justify-center gap-0.5 rounded-md text-[11px] focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-theme-text",
              active ? "font-semibold text-theme-accent" : "text-theme-text-muted",
            )}
          >
            <Icon aria-hidden className="size-[18px]" strokeWidth={1.5} />
            {text(TAB_LABELS[id])}
          </Link>
        );
      })}
    </nav>
  );
}

/** The account area of the creator header: next payout pill and the initials avatar (a link to the account). */
function PortalAccount() {
  const { text, locale } = useI18n();
  const { user } = useSession();
  const { dashboard } = useCreatorPortal();
  const name = dashboard?.creator.display_name ?? user?.display_name ?? "";
  const initials = name
    .split(/\s+/)
    .filter(Boolean)
    .map((word) => word[0])
    .join("")
    .slice(0, 2);
  const payout = dashboard?.next_payout;
  return (
    <>
      {payout ? (
        <CreatorPayoutPill
          label={text("next payout · {value0}", { value0: formatShortDate(payout.date, locale) })}
          amount={formatMoney(payout.amount_cents, locale)}
          hold={payout.status === "on_hold" ? { label: text("on hold"), href: partnersPath(locale, "payouts") } : undefined}
        />
      ) : null}
      <Link href={`/${locale}/profile`} aria-label={text("Your account")} className="rounded-full focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text">
        <HeaderAvatar initials={initials || "?"} label={name || text("Your account")} className="size-8 lg:size-[38px]" />
      </Link>
    </>
  );
}

/** What a signed-in account that is not a partner sees. */
export function NotPartnerState() {
  const { text } = useI18n();
  return (
    <PortalCard className="mx-auto mt-6 grid w-full max-w-xl gap-3 text-center" data-testid="not-partner">
      <h1 className="text-2xl text-theme-text">{text("This account is not a partner account")}</h1>
      <p className="text-[15px] leading-relaxed text-theme-text-muted">
        {text("The partner portal is for creators we invited to the Staryield partner program. If you were invited, sign in with the email address the invitation was sent to.")}
      </p>
      <p className="text-[15px] text-theme-text-muted">
        {text("Questions? Write to {value0}.", { value0: COMPANY.partnersEmail })}
      </p>
      <div className="mt-1 flex flex-wrap justify-center gap-3">
        <Button asChild variant="primary" size="m">
          <a href={`mailto:${COMPANY.partnersEmail}`}>{text("Write to us")}</a>
        </Button>
      </div>
    </PortalCard>
  );
}

function PortalLoading() {
  const { text } = useI18n();
  return (
    <div role="status" aria-busy="true" className="grid gap-4" data-testid="portal-loading">
      <p className="sr-only">{text("Loading your partner portal…")}</p>
      <Shimmer className="h-8 w-2/3" />
      <Shimmer className="h-40" />
      <Shimmer className="h-56" />
    </div>
  );
}

/** Dashboard-dependent gate: loading, not a partner, error with retry, or the page. */
function PortalGate({ children, tabs }: { children: React.ReactNode; tabs: boolean }) {
  const { dashboard, error, reload } = useCreatorPortal();
  let body: React.ReactNode;
  if (dashboard) body = children;
  else if (error && toApiError(error).code === "not_a_creator") body = <NotPartnerState />;
  else if (error) body = <ErrorState error={error} onRetry={reload} />;
  else body = <PortalLoading />;
  return (
    <PortalFrame tabs={tabs && Boolean(dashboard)} account={<PortalAccount />}>
      {body}
    </PortalFrame>
  );
}

export function PortalShell({ children, tabs = true }: { children: React.ReactNode; tabs?: boolean }) {
  const { locale } = useI18n();
  const router = useRouter();
  const { status, user } = useSession();
  useVisualViewport();

  React.useEffect(() => {
    if (status === "anonymous") router.replace(loginUrl(locale));
  }, [status, locale, router]);

  if (!user) {
    return (
      <PortalFrame tabs={false}>
        <PortalLoading />
      </PortalFrame>
    );
  }
  // Advisors and admins have no partner record: no request, just the explanation.
  if (user.role !== "client") {
    return (
      <PortalFrame tabs={false}>
        <NotPartnerState />
      </PortalFrame>
    );
  }
  return (
    <CreatorPortalProvider>
      <PortalGate tabs={tabs}>{children}</PortalGate>
    </CreatorPortalProvider>
  );
}
