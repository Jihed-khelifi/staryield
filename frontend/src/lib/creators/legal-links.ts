import type { Locale } from "@/i18n/config";

/** The public legal pages the portal links to. */
export function legalPath(locale: Locale | string, page: "creator-agreement"): string {
  return `/${locale}/${page}`;
}
