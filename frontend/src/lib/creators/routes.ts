/** Paths of the creator partner portal (`/[lang]/partners/...`). One place, so links and route matching agree. */
import type { Locale } from "@/i18n/config";

/** The pages of the portal's navigation, in order. */
export const PORTAL_NAV = ["dashboard", "links", "earnings", "payouts"] as const;
export type PortalNavId = (typeof PORTAL_NAV)[number];

/** Every route below `/partners` (the first segment after it). */
export const PARTNER_ROUTES = ["links", "earnings", "payouts", "book", "brief", "join"] as const;
export type PartnerRoute = (typeof PARTNER_ROUTES)[number];

export function partnersPath(locale: Locale | string, page?: PartnerRoute, query?: Record<string, string>): string {
  const base = page ? `/${locale}/partners/${page}` : `/${locale}/partners`;
  const search = query ? new URLSearchParams(query).toString() : "";
  return search ? `${base}?${search}` : base;
}

export function navPath(locale: Locale | string, id: PortalNavId): string {
  return id === "dashboard" ? partnersPath(locale) : partnersPath(locale, id);
}

/** The partner route of a screen (`["partners"]` → "dashboard"), or null when the screen is not below `/partners`. */
export function partnersScreen(screen: readonly string[]): PartnerRoute | "dashboard" | null {
  if (screen[0] !== "partners") return null;
  if (screen.length === 1) return "dashboard";
  if (screen.length === 2 && (PARTNER_ROUTES as readonly string[]).includes(screen[1])) return screen[1] as PartnerRoute;
  return null;
}

/** Where the sign-in / sign-up of an invitation lead back to (keeps the token). */
export function joinReturnPath(locale: Locale | string, token: string): string {
  return partnersPath(locale, "join", { token });
}
