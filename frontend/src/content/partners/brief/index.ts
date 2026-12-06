import type { Locale } from "@/i18n/config";
import type { CreatorBrief } from "@/content/partners/brief/types";
import briefEn from "@/content/partners/brief/en";
import briefEs from "@/content/partners/brief/es";
import briefFr from "@/content/partners/brief/fr";

export type { BriefBlock, BriefSection, CreatorBrief } from "@/content/partners/brief/types";

/**
 * The creator brief per locale. Like the legal documents it is plain data, imported by server components (the portal
 * page `/[lang]/partners/brief`), so its text is rendered to HTML once and never shipped in the client dictionary.
 */
export const creatorBriefs: Record<Locale, CreatorBrief> = { en: briefEn, es: briefEs, fr: briefFr };

export function getCreatorBrief(locale: Locale): CreatorBrief {
  return creatorBriefs[locale] ?? creatorBriefs.en;
}
