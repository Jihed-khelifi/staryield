/**
 * Site navigation as data (Figma "Navigation / Header" 1283:3516, "Navigation /
 * Tools menu" 1411:8134 and "Footer / Corporate" 1283:2192): what the header,
 * its tools menu and the phone menu list, with English source copy that is
 * translated where it is rendered (`text()`).
 *
 * A destination that has no page yet is a `soon` target: it is left out of the
 * menus until its route exists, so no link ever leads to a 404.
 */
import { psychicsPath } from "@/lib/psychics-link";
import { HUB_ROUTES } from "@/content/seo/hubs";

/** Where a navigation entry leads (the locale prefix is added when rendering). */
export type NavTarget =
  | { type: "path"; path: string }
  /** The advisors: the directory for signed-in clients, the home section for visitors. */
  | { type: "psychics" }
  /** A page that is designed but not built yet. */
  | { type: "soon" };

/** The locale-less path of a target, or null when it has no page yet. */
export function resolveTarget(target: NavTarget, signedIn: boolean): string | null {
  switch (target.type) {
    case "path":
      return target.path;
    case "psychics":
      return psychicsPath(signedIn);
    case "soon":
      return null;
  }
}

const path = (value: string): NavTarget => ({ type: "path", path: value });

export type NavLinkSpec = { id: string; label: string; target: NavTarget };

/** The top-level links of the public header, in order; the tools dropdown opens between advisors and articles. */
export const PUBLIC_NAV_BEFORE_TOOLS: readonly NavLinkSpec[] = [{ id: "advisors", label: "Our Advisors", target: { type: "psychics" } }];
export const PUBLIC_NAV_AFTER_TOOLS: readonly NavLinkSpec[] = [
  { id: "articles", label: "Articles", target: { type: "soon" } },
  { id: "pricing", label: "Pricing", target: path("/pricing") },
];

export type ToolSubLink = { id: string; label: string; target: NavTarget; badge?: string };
export type ToolItem = { id: string; label: string; description: string; target: NavTarget | null; subLinks?: readonly ToolSubLink[] };
export type ToolGroup = { id: string; label: string; items: readonly ToolItem[] };

export const TOOLS_GROUPS: readonly ToolGroup[] = [
  {
    id: "astrology",
    label: "ASTROLOGY",
    items: [
      { id: "natal-chart", label: "natal chart", description: "your full birth chart: planets, houses and aspects", target: path("/calculators/natal-chart") },
      { id: "astrological-chart", label: "astrological chart", description: "your sun, moon and rising, read in one wheel", target: path("/calculators/astrology") },
      { id: "compatibility", label: "zodiac compatibility", description: "how two signs love, clash and grow together", target: path(HUB_ROUTES.compatibility) },
    ],
  },
  {
    id: "numerology-tarot",
    label: "NUMEROLOGY & TAROT",
    items: [
      { id: "life-path", label: "life path number", description: "the number your birthday keeps whispering", target: path("/calculators/path-of-life") },
      { id: "birth-card", label: "birth card", description: "the major arcana card you were born under", target: path("/calculators/tarot-birth-card") },
      {
        id: "tarot-reading",
        label: "tarot reading",
        description: "pull the cards yourself or with a real reader",
        target: null,
        subLinks: [
          { id: "free-tarot", label: "free tarot reading", target: { type: "soon" } },
          { id: "live-tarot", label: "live tarot reading", target: { type: "psychics" }, badge: "10 min free" },
        ],
      },
    ],
  },
];

/** The dark promo card at the end of the tools menu. */
export const TOOLS_PROMO = {
  kicker: "LIVE ADVISORS",
  title: "your first 10 minutes are on us",
  body: "real astrologers, tarot readers and numerologists, online now.",
  cta: "MEET THE ADVISORS",
  target: { type: "psychics" } satisfies NavTarget,
} as const;

/** The footer row of the tools menu. */
export const TOOLS_FOOTER = {
  allTools: "see all free tools →",
  allToolsTarget: { type: "soon" } satisfies NavTarget,
  note: "all tools are free, no sign up needed for your first result",
} as const;
