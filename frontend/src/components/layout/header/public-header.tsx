"use client";

import * as React from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { LogOut } from "lucide-react";

import { PUBLIC_NAV_AFTER_TOOLS, PUBLIC_NAV_BEFORE_TOOLS, resolveTarget, type NavLinkSpec } from "@/config/navigation";
import { useI18n } from "@/i18n/i18n-provider";
import { useSignupFreeMinutes } from "@/lib/site-config/site-config-provider";
import { useAppearanceControl } from "@/components/layout/theme-sync";
import { useSession } from "@/lib/auth/session-provider";
import { PromoBanner } from "@/components/layout/promo-banner";
import { ChatShortcut } from "@/components/layout/chat-shortcut";
import { HeaderAccountActions } from "@/components/layout/header/header-account-actions";
import { HeaderBrand, HeaderChrome, HeaderNav, type HeaderNavEntry } from "@/components/layout/header/header-chrome";
import { HeaderMobileMenu } from "@/components/layout/header/mobile-menu";
import { isActivePath, targetHref } from "@/components/layout/header/nav-href";
import { PreferencesMenu } from "@/components/layout/header/preferences-menu";
import { HelpSupportBlock, useAccountLinks } from "@/components/layout/user-menu";
import { Button } from "@/components/ui/button";

/** The entries of the public navigation, in the viewer's language; entries without a page yet are left out. */
export function usePublicNavEntries(): HeaderNavEntry[] {
  const { text, locale } = useI18n();
  const { status } = useSession();
  const pathname = usePathname();
  const signedIn = status === "authenticated";
  const links = (specs: readonly NavLinkSpec[]): HeaderNavEntry[] =>
    specs.flatMap((spec) => {
      const href = targetHref(spec.target, locale, signedIn);
      return href ? [{ type: "link" as const, id: spec.id, label: text(spec.label), href, active: isActivePath(pathname, locale, resolveTarget(spec.target, signedIn)) }] : [];
    });
  const toolsActive = pathname.startsWith(`/${locale}/calculators/`);
  return [...links(PUBLIC_NAV_BEFORE_TOOLS), { type: "tools", active: toolsActive }, ...links(PUBLIC_NAV_AFTER_TOOLS)];
}

/**
 * The header of every public page (Figma "Navigation / Header" and
 * "Navigation / Header / Mobile"): promo bar, brand, the tools dropdown, the
 * preferences pill and the sign-up call to action; a signed-in visitor gets
 * the account actions instead. The appearance switch follows
 * FEATURES.themeToggle.
 */
export function PublicHeader({ promo = false }: { promo?: boolean }) {
  const { text, t, locale } = useI18n();
  const { status, user, signOut } = useSession();
  const control = useAppearanceControl();
  const minutes = useSignupFreeMinutes();
  const entries = usePublicNavEntries();
  const accountLinks = useAccountLinks();
  const signedIn = status === "authenticated" && Boolean(user);
  return (
    <HeaderChrome
      width="site"
      banner={promo ? <PromoBanner /> : null}
      brand={<HeaderBrand href={`/${locale}`} />}
      nav={<HeaderNav entries={entries} label={t("nav.menuTitle")} />}
      actions={
        <>
          <PreferencesMenu
            appearance={control}
            className={signedIn ? "max-md:hidden" : "max-lg:hidden"}
          />
          {/* revisions 3.0: chat shortcut with unread badge, every header, signed-in users only. */}
          <ChatShortcut />
          {signedIn ? (
            <HeaderAccountActions />
          ) : (
            <>
              <div className="hidden items-center gap-5 lg:flex">
                <span aria-hidden className="h-5 w-px bg-theme-border" />
                <Link href={`/${locale}/login`} className="rounded-sm text-[15px] text-theme-text focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-theme-text">
                  {text("Log In")}
                </Link>
                <Button asChild variant="primary" size="s" className="w-[127px]">
                  <Link href={`/${locale}/signup`}>{text("Sign Up")}</Link>
                </Button>
              </div>
              {/* Phones and tablets hide the pair above: keep the call to action in the bar (§27.2). */}
              <Button asChild variant="primary" size="s" className="lg:hidden" data-testid="header-signup-compact">
                <Link href={`/${locale}/signup`}>{text("Sign Up")}</Link>
              </Button>
            </>
          )}
          <HeaderMobileMenu
            entries={entries}
            account={(close) =>
              signedIn ? (
                <>
                  {accountLinks.map((link) => (
                    <Link key={link.href} onClick={close} href={`/${locale}${link.href}`} className="text-theme-text">
                      {text(link.label)}
                    </Link>
                  ))}
                  <HelpSupportBlock onNavigate={close} />
                  <button
                    type="button"
                    className="flex items-center gap-2 text-left text-theme-text"
                    onClick={() => {
                      close();
                      void signOut();
                    }}
                  >
                    <LogOut size={16} aria-hidden className="text-theme-amber" />
                    {text("Sign out")}
                  </button>
                </>
              ) : (
                <>
                  <Button asChild variant="primary" size="l" className="w-full">
                    <Link onClick={close} href={`/${locale}/signup`}>
                      {minutes > 0 ? text("SIGN UP · {value0} MIN FREE", { value0: minutes }) : text("Sign Up")}
                    </Link>
                  </Button>
                  <Button asChild variant="outlined" size="l" className="w-full">
                    <Link onClick={close} href={`/${locale}/login`}>
                      {text("LOG IN")}
                    </Link>
                  </Button>
                </>
              )
            }
          />
        </>
      }
    />
  );
}
