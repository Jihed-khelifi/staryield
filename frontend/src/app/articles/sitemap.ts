import type { MetadataRoute } from "next";
import { fetchArticlePage } from "@/lib/articles/server";
import { buildArticleSitemap } from "@/lib/seo/sitemap";

export const dynamic = "force-dynamic";

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const entries: MetadataRoute.Sitemap = [];
  let cursor: string | undefined;
  do {
    const page = await fetchArticlePage("en", cursor, 100);
    entries.push(...buildArticleSitemap(page.items));
    cursor = page.next;
  } while (cursor);
  return entries;
}
