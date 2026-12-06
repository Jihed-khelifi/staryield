"use client";

import * as React from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";

import { useI18n } from "@/i18n/i18n-provider";
import { cn } from "@/lib/utils";
import { HeaderBrand, HeaderChrome, HeaderNav, type HeaderNavEntry } from "@/components/layout/header/header-chrome";
import { isActiveHref } from "@/components/layout/header/nav-href";
import { PreferencesMenu } from "@/components/layout/header/preferences-menu";

export type CreatorNavItem = {
  id: string;
  /** Already translated by the caller. */
  label: string;
  /** Full href including the locale. */
  href: string;
};

/**
 * "Navigation / Header / Creator" (Figma 1481:11543): the same header frame as
 * the public one with the partner tag, the portal's own navigation and an
 * account area the portal fills (next payout, notifications, avatar).
 *
 * The portal passes its items and its account block; nothing else differs, so
 * this is a configuration of `HeaderChrome`, not a second header.
 */
export function CreatorHeader({
  items,
  account,
  homeHref,
  phoneNav = "row",
}: {
  items: readonly CreatorNavItem[];
  /** Rendered after the preferences pill: `CreatorPayoutPill`, a bell, `HeaderAvatar`... */
  account?: React.ReactNode;
  /** The brand's link; the first item's by default. */
  homeHref?: string;
  /**
   * Below `lg` the navigation is a scrollable row under the bar ("row"), or absent ("none") when the page has its own
   * phone navigation (the portal's bottom tab bar, Figma 1484:12102).
   */
  phoneNav?: "row" | "none";
}) {
  const { text, t, locale } = useI18n();
  const pathname = usePathname();
  // The portal's home is a prefix of every page, so the longest matching link wins.
  const current = items.filter((item) => isActiveHref(pathname, item.href)).sort((a, b) => b.href.length - a.href.length)[0];
  const entries: HeaderNavEntry[] = items.map((item) => ({ type: "link", id: item.id, label: item.label, href: item.href, active: item === current }));
  return (
    <HeaderChrome
      width="portal"
      brand={<HeaderBrand href={homeHref ?? items[0]?.href ?? `/${locale}`} tag={text("partner")} />}
      nav={<HeaderNav entries={entries} label={t("nav.menuTitle")} collapse={phoneNav === "none"} />}
      actions={
        <>
          <PreferencesMenu />
          {account}
        </>
      }
    />
  );
}

/** The "next payout · 1 jan  $274.00  [on hold]" pill of the creator header; every string comes formatted and translated. */
export function CreatorPayoutPill({
  label,
  amount,
  hold,
}: {
  label: string;
  amount: string;
  /** A warning chip inside the pill; a link when `href` is given. */
  hold?: { label: string; href?: string };
}) {
  const chip = "rounded-full bg-theme-warning-pill px-3 py-1 text-xs font-semibold text-theme-pill-text";
  return (
    <div className="flex items-center gap-2 rounded-full border border-theme-accent bg-theme-bg-alt py-1.5 pr-1.5 pl-3.5 max-sm:hidden" data-testid="creator-payout-pill">
      <span className="text-[13px] whitespace-nowrap text-theme-text-muted">{label}</span>
      <span className="text-sm font-semibold whitespace-nowrap text-theme-text">{amount}</span>
      {hold ? (
        hold.href ? (
          <Link href={hold.href} className={cn(chip, "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text")}>
            {hold.label}
          </Link>
        ) : (
          <span className={chip}>{hold.label}</span>
        )
      ) : null}
    </div>
  );
}

/** The round initials avatar of the creator header (gold, Castellar initials). */
export function HeaderAvatar({ initials, label, className }: { initials: string; label: string; className?: string }) {
  return (
    <span
      role="img"
      aria-label={label}
      className={cn("flex size-[38px] shrink-0 items-center justify-center rounded-full bg-theme-accent font-display text-[13px] text-theme-on-accent-soft", className)}
    >
      <span aria-hidden>{initials.slice(0, 2).toUpperCase()}</span>
    </span>
  );
}
