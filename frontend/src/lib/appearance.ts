"use client";

import * as React from "react";
import { currentTheme, DEFAULT_THEME, THEME_CHANGED } from "@/lib/theme";

export { THEMES as APPEARANCES, themeSlug as parseAppearance, type ThemeLabel as Appearance } from "@/lib/theme";

function subscribe(listener: () => void) {
  window.addEventListener(THEME_CHANGED, listener);
  return () => window.removeEventListener(THEME_CHANGED, listener);
}

/** The DOM is the cookie's live projection, including changes from account settings. */
export function useAppearance() {
  const appearance = React.useSyncExternalStore(subscribe, currentTheme, () => DEFAULT_THEME);
  return { appearance };
}
