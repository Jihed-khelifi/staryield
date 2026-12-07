/**
 * Creator codes (docs/creator-program.md §1 "Binding", §6). A page opened with `?code=LUNA` keeps the code for 30
 * days in localStorage (`staryield.creator_code`); the sign-up sends it as `attribution.creator_code` (password and
 * Google sign-ups alike) and the sign-up form shows it prefilled in the "Have a creator code?" field, where the person
 * can change or clear it. A code typed there is kept the same way, so the Google path and a reload keep it.
 *
 * Privacy: only the code and when it was kept are stored. Storage failures (private mode, blocked site data) are
 * ignored: the code is best effort and must never break a page. The parameter is removed from the address bar.
 */

export const CREATOR_CODE_KEY = "staryield.creator_code";
export const CREATOR_CODE_TTL_MS = 30 * 24 * 60 * 60 * 1000;
export const CREATOR_CODE_PARAM = "code";
export const CREATOR_CODE_MAX = 32;
/** Letters, digits, dash and underscore (the API upper-cases and matches exactly). */
const CODE = /^[A-Z0-9_-]{3,32}$/;

type Storage = Pick<globalThis.Storage, "getItem" | "setItem" | "removeItem">;

function browserStorage(): Storage | null {
  try {
    return typeof window !== "undefined" ? window.localStorage : null;
  } catch {
    return null;
  }
}

/** The code in canonical form (trimmed, upper case), or null when it cannot be one. */
export function normalizeCreatorCode(raw: string | null | undefined): string | null {
  if (typeof raw !== "string") return null;
  const code = raw.trim().toUpperCase();
  return CODE.test(code) ? code : null;
}

function remove(storage: Storage) {
  try {
    storage.removeItem(CREATOR_CODE_KEY);
  } catch {
    // Nothing more to do.
  }
}

/** The kept code, or null when missing, malformed or expired (bad entries are removed). */
export function loadCreatorCode(storage: Storage | null = browserStorage(), now = Date.now()): string | null {
  if (!storage) return null;
  let raw: string | null = null;
  try {
    raw = storage.getItem(CREATOR_CODE_KEY);
  } catch {
    return null;
  }
  if (!raw) return null;
  try {
    const value = JSON.parse(raw) as { code?: unknown; kept_at?: unknown } | null;
    const code = normalizeCreatorCode(typeof value?.code === "string" ? value.code : null);
    const kept = typeof value?.kept_at === "number" ? value.kept_at : NaN;
    if (!code || !Number.isFinite(kept) || now - kept > CREATOR_CODE_TTL_MS || kept - now > 60_000) throw new Error("invalid");
    return code;
  } catch {
    remove(storage);
    return null;
  }
}

/** Keep a code (a valid one replaces the previous; null or an invalid value clears it). Returns whether it is kept. */
export function keepCreatorCode(raw: string | null, storage: Storage | null = browserStorage(), now = Date.now()): boolean {
  if (!storage) return false;
  const code = normalizeCreatorCode(raw);
  if (!code) {
    remove(storage);
    return false;
  }
  try {
    storage.setItem(CREATOR_CODE_KEY, JSON.stringify({ code, kept_at: now }));
    return true;
  } catch {
    return false;
  }
}

/** The URL without `code` (and only it), or null when there is nothing to strip. */
export function stripCodeParam(href: string): string | null {
  try {
    const url = new URL(href);
    if (!url.searchParams.has(CREATOR_CODE_PARAM)) return null;
    url.searchParams.delete(CREATOR_CODE_PARAM);
    return url.pathname + url.search + url.hash;
  } catch {
    return null;
  }
}

export type CreatorCodeEnv = {
  href: string;
  storage: Storage | null;
  now: number;
  replaceUrl: (url: string) => void;
};

function defaultEnv(): CreatorCodeEnv | null {
  if (typeof window === "undefined") return null;
  return {
    href: window.location.href,
    storage: browserStorage(),
    now: Date.now(),
    replaceUrl: (url) => {
      try {
        // Keep the router's history state so client navigation still works.
        window.history.replaceState(window.history.state, "", url);
      } catch {
        // Some embedded browsers forbid replaceState; the code is harmless in the URL.
      }
    },
  };
}

/** Event the sign-up form listens to when a code is kept after it mounted. */
export const CREATOR_CODE_KEPT_EVENT = "staryield:creator-code-kept";

/** Read `?code=` from the landing URL, keep a valid code (the latest link wins) and strip the parameter. */
export function captureCreatorCode(env: CreatorCodeEnv | null = defaultEnv()): boolean {
  if (!env) return false;
  let url: URL;
  try {
    url = new URL(env.href);
  } catch {
    return false;
  }
  if (!url.searchParams.has(CREATOR_CODE_PARAM)) return false;
  const code = normalizeCreatorCode(url.searchParams.get(CREATOR_CODE_PARAM));
  const stripped = stripCodeParam(env.href);
  if (stripped !== null) env.replaceUrl(stripped);
  if (!code || !keepCreatorCode(code, env.storage, env.now)) return false;
  if (typeof window !== "undefined") window.dispatchEvent(new Event(CREATOR_CODE_KEPT_EVENT));
  return true;
}

/** The creator code to send with the sign-up, if one is kept. */
export function creatorCodeForSignup(now = Date.now()): string | undefined {
  return loadCreatorCode(browserStorage(), now) ?? undefined;
}

/** Forget the code once a sign-up used it. */
export function forgetCreatorCode() {
  const storage = browserStorage();
  if (storage) remove(storage);
}
