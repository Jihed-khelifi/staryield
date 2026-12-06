"use client";

import * as React from "react";

/**
 * Appearance preference of the header preferences menu (Figma 1660:13183):
 * light, dark or auto (follow the device). Only light has tokens today (see
 * theme-tokens.css), and the switch is hidden behind FEATURES.themeToggle, so
 * this only stores the choice and exposes it as `data-appearance` on <html>
 * for the dark tokens to key on later.
 */
export const APPEARANCES = ["light", "dark", "auto"] as const;
export type Appearance = (typeof APPEARANCES)[number];

export const DEFAULT_APPEARANCE: Appearance = "light";
export const APPEARANCE_STORAGE_KEY = "sy_appearance";

export function parseAppearance(value: unknown): Appearance {
  return APPEARANCES.find((item) => item === value) ?? DEFAULT_APPEARANCE;
}

const listeners = new Set<() => void>();

function readAppearance(): Appearance {
  try {
    return parseAppearance(window.localStorage.getItem(APPEARANCE_STORAGE_KEY));
  } catch {
    return DEFAULT_APPEARANCE;
  }
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  window.addEventListener("storage", listener);
  return () => {
    listeners.delete(listener);
    window.removeEventListener("storage", listener);
  };
}

function writeAppearance(next: Appearance) {
  try {
    window.localStorage.setItem(APPEARANCE_STORAGE_KEY, next);
  } catch {
    // Private mode: the choice lasts until the page closes.
  }
  document.documentElement.dataset.appearance = next;
  listeners.forEach((listener) => listener());
}

/** The stored appearance and its setter (light on the server and until the browser answers). */
export function useAppearance(): { appearance: Appearance; setAppearance: (next: Appearance) => void } {
  const appearance = React.useSyncExternalStore(subscribe, readAppearance, () => DEFAULT_APPEARANCE);
  return { appearance, setAppearance: writeAppearance };
}
