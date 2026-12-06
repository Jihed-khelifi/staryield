import { resolveTarget, type NavTarget } from "@/config/navigation";

/** The href of a navigation target for this language and session, or null when it has no page yet. */
export function targetHref(target: NavTarget, locale: string, signedIn: boolean): string | null {
  const path = resolveTarget(target, signedIn);
  return path === null ? null : `/${locale}${path}`;
}

/** Whether `pathname` is on `href` or below it. */
export function isActiveHref(pathname: string, href: string): boolean {
  return pathname === href || pathname.startsWith(`${href}/`);
}

/** Like `isActiveHref` for a locale-less `path`; hash-only targets never match. */
export function isActivePath(pathname: string, locale: string, path: string | null): boolean {
  if (!path || path.startsWith("#")) return false;
  return isActiveHref(pathname, `/${locale}${path}`);
}
