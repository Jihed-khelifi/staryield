import { API_URL } from "@/lib/api/config";

/** Short-link codes accepted by the API (§5.2). */
export const SHORT_LINK_CODE = /^[A-Za-z0-9_-]{3,32}$/;

/** Where `/go/:code` redirects: the API's click tracker, or the site root for malformed codes. */
export function shortLinkTarget(code: string, requestUrl: string, apiUrl: string = API_URL): string {
  if (SHORT_LINK_CODE.test(code)) return `${apiUrl}/l/${encodeURIComponent(code)}`;
  return new URL("/", requestUrl).toString();
}

/** Creator link segments (`/r/:slug` and `/r/:slug/:post`, docs/creator-program.md §6). */
export const CREATOR_LINK_SEGMENT = /^[A-Za-z0-9_-]{1,64}$/;

/**
 * Where `/r/...` redirects: the API's creator click tracker (it records the click, sets the attribution cookie and
 * redirects to the destination), or the site root for malformed paths (one or two segments are valid).
 */
export function creatorLinkTarget(path: readonly string[], requestUrl: string, apiUrl: string = API_URL): string {
  if (path.length >= 1 && path.length <= 2 && path.every((segment) => CREATOR_LINK_SEGMENT.test(segment)))
    return `${apiUrl}/r/${path.map(encodeURIComponent).join("/")}`;
  return new URL("/", requestUrl).toString();
}
