import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { isLocale } from "@/i18n/config";
import { SIGNS } from "@/lib/astro/zodiac";
import { signOfSlug } from "@/content/seo/compatibility/data";
import { zodiacPage } from "@/content/seo/compatibility/zodiac";
import { seoPageMetadata } from "@/content/seo/metadata";
import { CompatibilityCalculator } from "@/components/seo/compatibility-calculator";
import { CALCULATOR_ID, SeoArticle } from "@/components/seo/seo-article";

type Props = { params: Promise<{ lang: string; sign: string }> };
export const dynamicParams = false;

export function generateStaticParams() {
  return SIGNS.map((sign) => ({ sign: sign.toLowerCase() }));
}

async function resolvePage({ params }: Props) {
  const { lang, sign } = await params;
  const selected = signOfSlug(sign);
  if (!isLocale(lang) || !selected) notFound();
  return { lang, page: zodiacPage(lang, selected) };
}

export async function generateMetadata(props: Props): Promise<Metadata> {
  const { lang, page } = await resolvePage(props);
  return seoPageMetadata(page, lang);
}

export default async function ZodiacPage(props: Props) {
  const { lang, page } = await resolvePage(props);
  return (
    <SeoArticle
      page={page}
      locale={lang}
      family="compatibility"
      calculator={<CompatibilityCalculator id={CALCULATOR_ID} />}
    />
  );
}
