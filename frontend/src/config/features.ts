/**
 * Build-time feature flags of the site frontend. One typed object, one place:
 * a flag flips here and every component that reads it follows.
 */
export const FEATURES = {
  /**
   * Appearance (light / dark / auto) switch in the header preferences menu.
   * The Figma header carries it, but dark mode is out of scope for now, so the
   * switch stays hidden until the dark theme tokens exist.
   */
  themeToggle: false,
} as const;

export type FeatureFlags = { readonly [K in keyof typeof FEATURES]: boolean };
