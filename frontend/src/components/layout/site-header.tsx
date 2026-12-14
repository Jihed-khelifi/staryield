"use client";
import { useState, Fragment } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { Menu, LogOut } from "lucide-react";
import { useI18n } from "@/i18n/i18n-provider";
import { useSession } from "@/lib/auth/session-provider";
import { psychicsPath } from "@/lib/psychics-link";
import { cn } from "@/lib/utils";
import { SunLogo } from "@/components/brand/sun-logo";
import { ChatShortcut } from "@/components/layout/chat-shortcut";
import { useAppearanceControl } from "@/components/layout/theme-sync";
import { PreferencesMenu, AppearanceSwitch, LanguageOptions } from "./header/preferences-menu";
import { ToolsMenu, ToolsMenuPanel } from "./header/tools-menu";
import { HelpSupportBlock, UserAvatar, useAccountLinks } from "@/components/layout/user-menu";
import { HeaderAccountActions } from "@/components/layout/header/header-account-actions";
import { useMobileTabs } from "./mobile-navigation";
import { PublicHeader } from "@/components/layout/header/public-header";
import { WalletPill } from "@/components/psychic/header-actions";
import { Button } from "@/components/ui/button";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";

/**
 * The site header. Public pages get the Version 3 public header; the signed-in
 * app screens keep the wellness-center header (Figma read-me: logged-in screens
 * keep their own header).
 */
export function SiteHeader({
  publicSite = false,
  promo = false,
}: {
  publicSite?: boolean;
  promo?: boolean;
}) {
  return publicSite ? <PublicHeader promo={promo} /> : <AppHeader />;
}

function AppHeader() {
  const { text, locale, t } = useI18n();
  const { status, user, signOut } = useSession();
  const pathname = usePathname();
  const control = useAppearanceControl();
  const [open, setOpen] = useState(false);
  const signedIn = status === "authenticated" && Boolean(user);
  // Advisors work from the chatroom and their profile (Figma 1174:2294).
  const advisor = signedIn && user?.role === "psychic";
  const items = advisor
    ? [
        ["Chats", "/chatroom"],
        ["My Space", "/profile"],
      ]
    : [
        ["Our Advisors", psychicsPath(signedIn)],
        ["Chats", "/chatroom"],
        ["My Space", "/profile"],
      ];
  const active = (href: string) => pathname.startsWith(`/${locale}${href}`);
  const accountLinks = useAccountLinks();
  const { tabs, current } = useMobileTabs();
  return (
    <header className="site-header">
      <Link className="brand" href={`/${locale}`}>
        <SunLogo />
        <span>{text("Staryield")}</span>
      </Link>
      <nav aria-label={t("nav.menuTitle")} className="desktop-nav">
        {items.map(([label, href]) => href === "/chatroom" && signedIn ? (
          <ChatShortcut key={href} layout="nav" />
        ) : (
          <Fragment key={href}>
            {!advisor && href === "/profile" ? <ToolsMenu /> : null}
            <Link
              className={active(href) ? "active" : ""}
              aria-current={active(href) ? "page" : undefined}
              href={`/${locale}${href}`}
            >
              {text(label)}
              </Link>
          </Fragment>
        ))}
      </nav>
      <div className="header-actions">
        <PreferencesMenu appearance={control} className={cn(signedIn && "max-lg:hidden")} />
        {/* On narrow pages without a tab bar, keep the shortcut in the header. */}
        <ChatShortcut className="header-chat-fallback" />
        {!signedIn ? (
          <div className="flex items-center gap-4">
            <Link href={`/${locale}/login`}>{text("Log In")}</Link>
            <Button asChild className="gold-button max-md:hidden">
              <Link href={`/${locale}/signup`}>{text("Sign Up")}</Link>
            </Button>
          </div>
        ) : (
          <HeaderAccountActions />
        )}
        <Sheet open={open} onOpenChange={setOpen}>
          <SheetTrigger asChild>
            <Button
              variant="ghost"
              size="icon"
              aria-label={t("nav.openMenu")}
              className={signedIn ? "lg:hidden rounded-full p-0" : "hidden"}
              data-testid="mobile-menu-trigger"
            >
              {signedIn ? <UserAvatar size={32} /> : <Menu />}
            </Button>
          </SheetTrigger>
          <SheetContent className="max-h-dvh overflow-y-auto pb-[max(1.5rem,env(safe-area-inset-bottom))]">
            <SheetHeader>
              <SheetTitle>{text("Staryield")}</SheetTitle>
            </SheetHeader>
            <nav className="flex flex-col gap-6 px-6">
              {advisor ? <WalletPill className="self-start" onNavigate={() => setOpen(false)} /> : null}
              {signedIn ? (
                <>
                  {/* The chatroom hides the bottom bar on phones: the same destinations live here. */}
                  <ul className="flex flex-col gap-1" aria-label={text("Main navigation")} data-testid="mobile-menu-links">
                    {tabs.map(({ label, href, icon: Icon }) => (
                      <li key={label}>
                        <Link
                          onClick={() => setOpen(false)}
                          href={`/${locale}${href}`}
                          className="mobile-menu-link"
                          aria-current={current?.href === href ? "page" : undefined}
                        >
                          <Icon size={18} strokeWidth={1.5} aria-hidden />
                          {text(label)}
                        </Link>
                      </li>
                    ))}
                  </ul>
                  {accountLinks
                    .filter((l) => !tabs.some((m) => m.href === l.href))
                    .map((l) => (
                      <Link key={l.href} onClick={() => setOpen(false)} href={`/${locale}${l.href}`}>
                        {text(l.label)}
                      </Link>
                    ))}
                </>
              ) : (
                items.map(([label, href]) => (
                  <Link key={href} onClick={() => setOpen(false)} href={`/${locale}${href}`}>
                    {text(label)}
                  </Link>
                ))
              )}
              {signedIn ? <HelpSupportBlock onNavigate={() => setOpen(false)} /> : null}
              {signedIn ? (
                <button
                  type="button"
                  className="flex items-center gap-2 text-left"
                  onClick={() => {
                    setOpen(false);
                    void signOut();
                  }}
                >
                  <LogOut size={16} aria-hidden className="text-amber" />
                  {text("Sign out")}
                </button>
              ) : (
                <>
                  <Link onClick={() => setOpen(false)} href={`/${locale}/login`}>
                    {text("Log In ")}
                  </Link>
                  <Link onClick={() => setOpen(false)} href={`/${locale}/signup`}>
                    {text("Sign Up ")}
                  </Link>
                </>
              )}
              {!advisor && (
                <details>
                  <summary className="cursor-pointer">{text("Tools")}</summary>
                  <ToolsMenuPanel layout="stacked" onNavigate={() => setOpen(false)} />
                </details>
              )}
              <AppearanceSwitch control={control} />
              <LanguageOptions variant="row" onChosen={() => setOpen(false)} />
            </nav>
          </SheetContent>
        </Sheet>
      </div>
    </header>
  );
}

export { MobileNavigation } from "./mobile-navigation";
