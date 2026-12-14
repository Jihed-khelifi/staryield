/* eslint-disable @next/next/no-img-element */
import Link from "next/link";
import { notFound } from "next/navigation";
import { PublicFrame } from "@/components/layout/public-frame";
import { authorSlug, categories, fetchArticle } from "@/lib/articles/server";
import { discoveryCopy } from "@/lib/seo/discovery";
import { DEFAULT_IMAGE_ALT } from "@/lib/seo/pages";
import { pageMetadata } from "@/lib/seo/site";

type Props = { params: Promise<{ lang: string; slug: string }> };
async function read(props: Props) {
  const { lang, text } = await discoveryCopy(props);
  const { slug } = await props.params;
  const article = await fetchArticle(lang, slug);
  if (!article) notFound();
  return { article, lang, text };
}

export async function generateMetadata(props: Props) {
  const { article, lang, text } = await read(props);
  return pageMetadata({
    locale: lang,
    route: "/articles/" + article.slug,
    title: article.title,
    description: article.summary,
    type: "article",
    image: article.cover_url ? { url: article.cover_url } : undefined,
    imageAlt: article.cover_alt || text(DEFAULT_IMAGE_ALT),
  });
}

export default async function ArticlePage(props: Props) {
  const { article, lang, text } = await read(props);
  return (
    <PublicFrame mainClassName="wellness-bg px-4 py-8 lg:py-16">
      <article className="mx-auto grid max-w-3xl gap-6 rounded-2xl bg-theme-surface p-5 [overflow-wrap:anywhere] lg:p-12">
        <Link className="text-theme-accent-strong underline" href={`/${lang}/articles`}>
          ← {text("Articles")}
        </Link>
        {article.category && <Link className="sy-kicker" href={`/${lang}/articles?category=${article.category}`}>{text(categories[article.category])}</Link>}
        <h1 className="font-serif text-4xl lg:text-5xl">{article.title}</h1>
        <p className="text-xl text-theme-text-muted italic">{article.summary}</p>
        {article.author && <Link className="underline" href={`/${lang}/articles/authors/${encodeURIComponent(authorSlug(article.author))}`}>{article.author}</Link>}
        {article.cover_url && <img src={article.cover_url} alt={article.cover_alt} className="aspect-video w-full rounded-md object-cover" />}
        <time dateTime={article.updated_at} className="border-b border-theme-border pb-5 text-sm">
          {new Intl.DateTimeFormat(lang, { dateStyle: "long", timeZone: "Europe/Rome" }).format(new Date(article.updated_at))}
        </time>
        {article.body.split(/\n\s*\n/).map((paragraph, index) => (
          <p key={index} className="text-lg leading-relaxed whitespace-pre-line">
            {paragraph}
          </p>
        ))}
        <Link className="underline" href={`/${lang}/disclaimer`}>
          {text("Full Disclaimer")}
        </Link>
      </article>
    </PublicFrame>
  );
}
