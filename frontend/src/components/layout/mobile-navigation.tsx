"use client";

import { ChartNoAxesCombined, MessageCircle, Orbit, Sparkles, Sun, UserRound } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";

import { ChatShortcut } from "./chat-shortcut";
import { useI18n } from "@/i18n/i18n-provider";
import { useSession } from "@/lib/auth/session-provider";

const today = { label: "Today", href: "/profile", icon: Sun };
const chats = { label: "Chats", href: "/chatroom", icon: MessageCircle };
const me = { label: "Me", href: "/profile/settings", icon: UserRound };
const clientTabs = [
  today,
  { label: "Advisors", href: "/psychics", icon: Sparkles },
  chats,
  { label: "My chart", href: "/profile/chart", icon: Orbit },
  me,
];
const advisorTabs = [today, chats, { label: "Analytics", href: "/profile/analytics", icon: ChartNoAxesCombined }, me];

export function useMobileTabs() {
  const { locale } = useI18n();
  const { user } = useSession();
  const path = usePathname().slice(locale.length + 1);
  const tabs = user?.role === "psychic" ? advisorTabs : clientTabs;
  const current = tabs.find(({ href }) => path === href || (href !== today.href && path.startsWith(href + "/")))
    ?? (path.startsWith("/profile/") ? me : undefined);
  return { tabs, current };
}

/** The conversation switcher replaces the bottom bar while the composer is open. */
export function MobileNavigation({ compact = false, onNavigate }: { compact?: boolean; onNavigate?: () => void }) {
  const { text, locale } = useI18n();
  const { tabs, current } = useMobileTabs();
  return (
    <nav className={compact ? "chat-quick-links" : "mobile-navigation"} aria-label={text("Main navigation")}
      data-testid={compact ? "chat-quick-links" : undefined}>
      {tabs.map(({ label, href, icon: Icon }) => href === chats.href && !compact ? (
        <ChatShortcut key={href} layout="tab" />
      ) : (
        <Link key={href} href={`/${locale}${href}`} onClick={onNavigate} aria-current={current?.href === href ? "page" : undefined}>
          <Icon size={compact ? 16 : 20} strokeWidth={1.5} aria-hidden />
          <span>{text(label)}</span>
        </Link>
      ))}
    </nav>
  );
}
