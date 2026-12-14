import { notFound } from "next/navigation";
import { ArticleList } from "@/components/discovery/article-list";
import { authorName } from "@/lib/articles/server";
import { discoveryCopy } from "@/lib/seo/discovery";
import { DEFAULT_IMAGE_ALT } from "@/lib/seo/pages";
import { pageMetadata } from "@/lib/seo/site";
type Props = {
  params: Promise<{ lang: string; slug: string }>;
  searchParams: Promise<{ cursor?: string; q?: string; category?: string }>;
};
async function read(props: Props) {
  const { slug } = await props.params;
  const name = authorName(slug);
  if (!name) notFound();
  return { name, slug, ...(await discoveryCopy(props)) };
}
export async function generateMetadata(props: Props) {
  const { name, lang, text, slug } = await read(props);
  return pageMetadata({
    locale: lang,
    route: "/articles/authors/" + slug,
    title: text("Articles by {name}", { name }),
    description: text("The Staryield journal"),
    imageAlt: text(DEFAULT_IMAGE_ALT),
  });
}
export default async function Author(props: Props) {
  const { name } = await read(props);
  return <ArticleList params={props.params} searchParams={props.searchParams} byline={name} />;
}
