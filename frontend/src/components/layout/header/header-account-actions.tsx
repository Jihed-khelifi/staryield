"use client";

import { useI18n } from "@/i18n/i18n-provider";
import { useSession } from "@/lib/auth/session-provider";
import { UserMenu } from "@/components/layout/user-menu";
import { NotificationBell } from "@/components/notifications/notification-bell";
import { AdvisorHeaderActions } from "@/components/psychic/header-actions";
import { TopUpLink } from "@/components/billing/top-up/top-up-provider"; // revisions 5.0

/**
 * What a signed-in user sees at the end of every site header: an advisor's
 * wallet and availability, or a client's notification bell and balance (opens the top-up
 * in place), followed by the account menu. One component for the
 * public and the app header, so they cannot drift.
 */
export function HeaderAccountActions() {
  const { text, locale } = useI18n();
  const { user, wallet } = useSession();
  if (user?.role === "psychic") return <AdvisorHeaderActions />;
  return (
    <>
      <NotificationBell />
      {user?.role === "client" ? (
        // revisions 5.0: the balance opens the top-up in place; the href stays for middle-click and no-JS.
        <TopUpLink
          href={`/${locale}/credits`}
          className="balance-pill"
          aria-label={text("Balance: {value0} credits", { value0: wallet?.balance ?? 0 })}
        >
          <span aria-hidden className="text-theme-accent">✦ </span>
          {(wallet?.balance ?? 0).toLocaleString(locale)}{" "}
          <span className="balance-pill-unit">{text("credits")}</span>
          <span className="gold-button ml-1 hidden px-2 py-0.5 text-xs min-[380px]:inline !rounded-full !font-serif !normal-case">{text("top up")}</span>
        </TopUpLink>
      ) : null}
      <UserMenu className="user-menu-trigger hidden lg:flex" />
    </>
  );
}
