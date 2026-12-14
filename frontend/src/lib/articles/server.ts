import { cache } from "react";
import type { Locale } from "@/i18n/config";
import { API_URL } from "@/lib/api/config";

export const categories = { tarot: "Tarot", astrology: "Astrology", numerology: "Numerology", love: "Love", moon: "Moon and transits" } as const;
export type Category = keyof typeof categories;
export type ArticleFilter = { q?: string; category?: Category; author?: string };
export function isCategory(value: string): value is Category {
  return Object.hasOwn(categories, value);
}
const cover = /^https:\/\/assets\.staryield\.net\/assets\/(?:[a-zA-Z0-9_-]+\/)*[a-zA-Z0-9_-]+\.(?:jpg|jpeg|png|webp|avif)$/;
export type ArticleSummary = { category?: Category | ""; author?: string; cover_url?: string; cover_alt?: string; slug: string; title: string; summary: string; updated_at: string };
export type Article = ArticleSummary & { body: string };
const slugPattern = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;
export const cursorPattern = /^[a-f0-9]{8}-(?:[a-f0-9]{4}-){3}[a-f0-9]{12}$/i;

function isSummary(value: unknown): value is ArticleSummary {
  return (
    !!value &&
    typeof value === "object" &&
    (!("category" in value) || value.category === "" || (typeof value.category === "string" && isCategory(value.category))) &&
    (!("author" in value) || typeof value.author === "string") &&
    (!("cover_url" in value) || (typeof value.cover_url === "string" && cover.test(value.cover_url) &&
      "cover_alt" in value && typeof value.cover_alt === "string" && value.cover_alt.trim().length > 0)) &&
    "slug" in value &&
    typeof value.slug === "string" &&
    slugPattern.test(value.slug) &&
    "title" in value &&
    typeof value.title === "string" &&
    "summary" in value &&
    typeof value.summary === "string" &&
    "updated_at" in value &&
    typeof value.updated_at === "string" &&
    Number.isFinite(Date.parse(value.updated_at))
  );
}
function request(path: string, locale: Locale) {
  return fetch(`${API_URL}/api/v1/articles${path}`, {
    headers: { Accept: "application/json", "X-Locale": locale },
    cache: "no-store",
    signal: AbortSignal.timeout(5000),
  });
}

// React deduplicates metadata and page reads for the current request only.
// A network error must never become a permanent not-found response.
export const fetchArticle = cache(async (locale: Locale, slug: string): Promise<Article | null> => {
  if (slug.length > 90 || !slugPattern.test(slug)) return null;
  const res = await request(`/${slug}?locale=${locale}`, locale);
  if (res.status === 404) return null;
  if (!res.ok) throw new Error("Article unavailable");
  const value: unknown = await res.json();
  if (!isSummary(value) || value.slug !== slug || !("body" in value) || typeof value.body !== "string") throw new Error("Invalid article");
  return { ...value, body: value.body };
});

export async function fetchArticlePage(locale: Locale, cursor?: string, limit = 12, filters: ArticleFilter = {}) {
  const query = new URLSearchParams({ locale, limit: String(limit) });
  for (const [key, value] of Object.entries(filters)) if (value) query.set(key, value);
  if (cursor) query.set("cursor", cursor);
  const res = await request(`?${query}`, locale);
  if (!res.ok) throw new Error("Articles unavailable");
  const data: unknown = await res.json();
  if (!data || typeof data !== "object" || !("items" in data) || !Array.isArray(data.items) || !data.items.every(isSummary))
    throw new Error("Invalid article list");
  const next = "next_cursor" in data ? data.next_cursor : undefined;
  if (
    next !== undefined &&
    (typeof next !== "string" || !cursorPattern.test(next) || (cursor !== undefined && next.toLowerCase() >= cursor.toLowerCase()))
  )
    throw new Error("Invalid article cursor");
  const items: ArticleSummary[] = data.items;
  return { items, next };
}

// Until a pen name has its own slug, keep even accented names reversible and
// collision-free. Dot segments and path separators never enter a URL.
export function authorSlug(name:string){
 return /^[\p{L}\p{N}_-]+$/u.test(name)?name:"~"+Buffer.from(name).toString("base64url");
}
export function authorName(slug:string){
 if(!slug||slug.length>430)return null;
 const name=slug.startsWith("~")?Buffer.from(slug.slice(1),"base64url").toString():slug;
 return name&&name.trim()===name&&[...name].length<=80&&!/\p{Cc}/u.test(name)&&authorSlug(name)===slug?name:null;
}
