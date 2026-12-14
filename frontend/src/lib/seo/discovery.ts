import { notFound } from "next/navigation";
import { isLocale } from "@/i18n/config";
import { getDictionary } from "@/i18n/dictionaries";
import { createTranslateCopy } from "@/i18n/translate-copy";
import { DEFAULT_IMAGE_ALT, PAGE_SEO } from "@/lib/seo/pages";
import { pageMetadata } from "@/lib/seo/site";

export type DiscoveryProps = { params: Promise<{ lang: string }> };

export async function discoveryCopy({ params }: DiscoveryProps) {
  const { lang } = await params;
  if (!isLocale(lang)) notFound();
  const text = createTranslateCopy((await getDictionary(lang)).copy);
  return { lang, text };
}

export function discoveryMetadata(route: "articles" | "tools" | "tarot" | "tarot/cards" | "tarot-reading" | "start") {
  return async (props: DiscoveryProps) => {
    const { lang, text } = await discoveryCopy(props);
    const seo = PAGE_SEO[route];
    return pageMetadata({
      locale: lang,
      route: "/" + route,
      title: text(seo.title),
      description: text(seo.description),
      imageAlt: text(DEFAULT_IMAGE_ALT),
    });
  };
}
