/** The "make a link for every post" form (docs/creator-program.md §5: `POST /me/creator/links`, post_name 1..80). */
import * as yup from "yup";

import type { TranslateCopy } from "@/i18n/translate-copy";
import { PLATFORMS } from "@/lib/api/creators";

export const POST_NAME_MAX = 80;

export const creatorLinkSchema = (text: TranslateCopy) =>
  yup.object({
    platform: yup
      .string()
      .required(text("Choose where you are posting."))
      .oneOf([...PLATFORMS], text("Choose where you are posting.")),
    post_name: yup
      .string()
      .trim()
      .required(text("Name this post."))
      .max(POST_NAME_MAX, text("Use at most {value0} characters.", { value0: POST_NAME_MAX })),
  });

export type CreatorLinkValues = { platform: string; post_name: string };

/** The URL slug a post name becomes ("Full moon tarot pull · 15 Dec" → "full-moon-tarot-pull-15-dec"); the API has the last word. */
export function postSlug(name: string): string {
  return name
    .normalize("NFKD")
    .replace(/[̀-ͯ]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 48)
    .replace(/-+$/g, "");
}
