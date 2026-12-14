/** One preference for settings, profile updates and the first server render. */
export const THEME_COOKIE = "sy_theme";
export const THEMES = ["light", "dark", "system"] as const;
export type ThemeLabel = (typeof THEMES)[number];
export const DEFAULT_THEME: ThemeLabel = "light";
export const THEME_CHANGED = "staryield:theme";

export function themeSlug(value: unknown): ThemeLabel {
  // Legacy Warm Beige and Light Cream profiles and cookies both render light.
  if (value === "auto") return "system";
  return THEMES.find((theme) => theme === value) ?? DEFAULT_THEME;
}

export const parseThemeCookie = themeSlug;

export function themeFromCookieHeader(cookie: string): ThemeLabel {
  return themeSlug(cookie.match(/(?:^|;\s*)sy_theme=([^;]*)/)?.[1]);
}

export function currentTheme(): ThemeLabel {
  if (typeof document === "undefined") return DEFAULT_THEME;
  return document.documentElement.hasAttribute("data-system-theme")
    ? "system"
    : themeSlug(document.documentElement.dataset.theme);
}

export function applyTheme(theme: ThemeLabel) {
  if (typeof document === "undefined") return;
  const root = document.documentElement;
  root.toggleAttribute("data-system-theme", theme === "system");
  if (theme === "system") delete root.dataset.theme;
  else root.dataset.theme = theme;
  const secure = window.location.protocol === "https:" ? "; secure" : "";
  document.cookie = `${THEME_COOKIE}=${theme}; path=/; max-age=31536000; samesite=lax${secure}`;
  window.dispatchEvent(new Event(THEME_CHANGED));
}
