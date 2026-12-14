/**
 * Build-time feature flags of the site frontend. One typed object, one place:
 * a flag flips here and every component that reads it follows.
 */
export const FEATURES = {
  themeToggle: true,
} as const;

export type FeatureFlags = { readonly [K in keyof typeof FEATURES]: boolean };
