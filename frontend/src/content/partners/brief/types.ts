/**
 * The creator brief (docs/creator-program.md §12): practical do's and don'ts for creators, rendered by the portal
 * page `/[lang]/partners/brief`. Plain structured text (no markup): the portal decides how to show each block.
 *
 * Section ids and block types must be identical in every locale so anchors (`#disclose-every-post`) and the portal's
 * table of contents keep working when a creator switches language; `brief.test.ts` checks the mirror.
 */
export type BriefBlock =
  | { type: "p"; text: string }
  | { type: "ul"; items: string[] }
  | { type: "ol"; items: string[] }
  /** A ready-to-use line for a platform (the portal offers a "copy" button); `label` names the platform. */
  | { type: "example"; label: string; text: string };

export type BriefSection = {
  /** Stable anchor, identical in every locale. */
  id: string;
  title: string;
  blocks: BriefBlock[];
};

export type CreatorBrief = {
  /** ISO date of the last substantive change; must match across locales. */
  lastUpdated: string;
  title: string;
  /** One or two sentences shown under the title. */
  summary: string;
  sections: BriefSection[];
};
