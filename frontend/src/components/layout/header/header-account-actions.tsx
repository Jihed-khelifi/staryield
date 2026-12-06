"use client";

import { useI18n } from "@/i18n/i18n-provider";
import { useSession } from "@/lib/auth/session-provider";
import { UserMenu } from "@/components/layout/user-menu";
import { NotificationBell } from "@/components/notifications/notification-bell";
import { AdvisorHeaderActions } from "@/components/psychic/header-actions";
import { TopUpLink } from "@/components/billing/top-up/top-up-provider"; // revisions 5.0

/**
 * What a signed-in user sees at the end of every site header: an advisor's
 * wallet and availability, or a client's balance (opens the top-up in place),
 * then the notification bell and the account menu. One component for the
 * public and the app header, so they cannot drift.
 */
export function HeaderAccountActions() {
  const { text, locale } = useI18n();
  const { user, wallet } = useSession();
  if (user?.role === "psychic") return <AdvisorHeaderActions />;
  return (
    <>
      {user?.role === "client" ? (
        // revisions 5.0: the balance opens the top-up in place; the href stays for middle-click and no-JS.
        <TopUpLink
          href={`/${locale}/credits`}
          className="balance-pill"
          aria-label={text("Balance: {value0} credits", { value0: wallet?.balance ?? 0 })}
        >
          <span className="lg:hidden">✦ </span>
          <span className="hidden lg:inline">{text("Balance: ")}</span>
          {(wallet?.balance ?? 0).toLocaleString(locale)}{" "}
          <span className="balance-pill-unit md:capitalize">{text("credits")}</span>
        </TopUpLink>
      ) : null}
      <NotificationBell />
      <UserMenu className="user-menu-trigger hidden md:flex" />
    </>
  );
}
