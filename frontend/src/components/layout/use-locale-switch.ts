"use client";

import { usePathname, useRouter } from "next/navigation";

import { localePath, locales, type Locale } from "@/i18n/config";
import { useI18n } from "@/i18n/i18n-provider";

/**
 * Changing the site language: remembers the choice in the locale cookie (the
 * proxy honours it on later visits) and moves to the same page, query and
 * anchor in the other language. The one place that does it, used by every
 * language control (header menus, mobile menu).
 */
export function useLocaleSwitch() {
  const { locale } = useI18n();
  const pathname = usePathname();
  const router = useRouter();

  function switchTo(next: Locale) {
    if (next === locale) return;
    // Writing the locale cookie is an intentional browser side effect in this event handler.
    document.cookie = `STARYIELD_LOCALE=${next}; path=/; max-age=31536000; samesite=lax`;
    router.replace(localePath(`${pathname}${window.location.search}${window.location.hash}`, next), { scroll: false });
  }

  return { locale, locales, switchTo };
}
