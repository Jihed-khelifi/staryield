/* eslint-disable @next/next/no-img-element */
import Link from "next/link";
import { notFound } from "next/navigation";
import { PublicFrame } from "@/components/layout/public-frame";
import { HUB_KEYS, HUB_LABELS, HUB_ROUTES } from "@/content/seo/hubs";
import { authorSlug, categories, cursorPattern, fetchArticlePage, isCategory, type ArticleFilter } from "@/lib/articles/server";
import { discoveryCopy, type DiscoveryProps } from "@/lib/seo/discovery";

type Search = Partial<Record<keyof ArticleFilter | "cursor", string | string[]>>;

export async function ArticleList(props: DiscoveryProps & { searchParams: Promise<Search>; byline?: string }) {
  const { lang, text } = await discoveryCopy(props);
  const {
    cursor,
    q = "",
    author = "",
    category = "",
  } = { ...(await props.searchParams), ...(props.byline ? { author: props.byline } : {}) };
  if (cursor !== undefined && (typeof cursor !== "string" || !cursorPattern.test(cursor))) notFound();
  if (
    typeof q !== "string" ||
    [...q].length > 100 ||
    typeof author !== "string" ||
    [...author].length > 80 ||
    /[\r\n\0]/.test(q + author) ||
    typeof category !== "string" ||
    (category && !isCategory(category))
  )
    notFound();
  const filters: ArticleFilter = { q: q.trim(), author, category: isCategory(category) ? category : undefined };
  const { items, next } = await fetchArticlePage(lang, cursor, 10, filters);
  const base = `/${lang}/articles`;
  if (props.byline && !cursor && !q && !category && !items.length) notFound();
  const route = props.byline ? base + "/authors/" + authorSlug(props.byline) : base;
  const href = (changes: Record<string, string>) => {
    const query = new URLSearchParams();
    for (const [key, value] of Object.entries({ ...filters, ...changes }))
      if (value && !(key === "author" && props.byline)) query.set(key, value);
    return query.size ? route + "?" + query : route;
  };
  const date = new Intl.DateTimeFormat(lang, { dateStyle: "long", timeZone: "Europe/Rome" });
  return (
    <PublicFrame mainClassName="wellness-bg">
      <div className="mx-auto grid max-w-[1264px] gap-7 px-5 py-10 lg:gap-10 lg:px-8 lg:py-14">
        <header className="space-y-3">
          <p className="sy-kicker">{text("The Staryield journal")}</p>
          <h1 className="text-4xl lg:text-5xl">
            {props.byline ? text("Articles by {name}", { name: props.byline }) : text("Articles")}
          </h1>
          <p className="text-lg font-light">{text("Tarot, astrology and numerology, explained by people who read.")}</p>
        </header>
        <form
          action={route}
          role="search"
          className="flex min-w-0 items-center gap-2 rounded-md border border-theme-border bg-theme-surface p-1.5"
        >
          <input
            key={q}
            name="q"
            type="search"
            defaultValue={q}
            maxLength={100}
            placeholder={text("Search articles")}
            aria-label={text("Search articles")}
            className="min-h-11 min-w-0 flex-1 px-2 text-base"
          />
          {category && <input type="hidden" name="category" value={category} />}
          {author && !props.byline && <input type="hidden" name="author" value={author} />}
          <button className="min-h-11 px-3 underline">{text("Search")}</button>
        </form>
        <nav className="flex flex-wrap gap-2" aria-label={text("Article categories")}>
          {[["", "All"], ...Object.entries(categories)].map(([key, label]) => (
            <Link
              key={key}
              prefetch={false}
              href={href({ category: key })}
              aria-current={category === key ? "page" : undefined}
              className="rounded-full border border-theme-accent px-4 py-2 aria-[current]:bg-theme-band aria-[current]:text-theme-on-band"
            >
              {text(label)}
            </Link>
          ))}
        </nav>
        {(q || author || category) && (
          <Link className="underline" href={base}>
            {text("Clear filters")}
          </Link>
        )}
        {!items.length && (
          <p role="status">
            {text(q || author || category ? "No articles match these filters." : "New articles will appear here.")}
          </p>
        )}
        <div className="grid min-w-0 gap-x-6 gap-y-9 sm:grid-cols-2 lg:grid-cols-3">
          {items.map((item, index) => {
            const featured = index === 0 && !cursor;
            return (
              <Link
                key={item.slug}
                href={base + "/" + item.slug}
                prefetch={false}
                className={`group grid min-w-0 content-start gap-3 [overflow-wrap:anywhere] ${featured ? "col-span-full items-center rounded-md border border-theme-border bg-theme-surface p-5 lg:grid-cols-2 lg:gap-10 lg:p-7" : ""}`}
              >
                {item.cover_url ? (
                  <img
                    alt={item.cover_alt}
                    src={item.cover_url}
                    loading={featured ? "eager" : "lazy"}
                    className={`w-full rounded-md object-cover ${featured ? "aspect-video" : "aspect-[2.5]"}`}
                  />
                ) : (
                  <div
                    aria-hidden
                    className={`grid place-content-center rounded-md bg-theme-band font-display text-5xl text-theme-on-band ${featured ? "aspect-video" : "aspect-[2.5]"}`}
                  >
                    ✧
                  </div>
                )}
                <div className="grid min-w-0 gap-2">
                  {item.category && <p className="sy-kicker">{text(categories[item.category])}</p>}
                  <h2 className={`group-hover:underline ${featured ? "text-3xl lg:text-4xl" : "text-xl"}`}>{item.title}</h2>
                  <p className="font-light text-theme-text-muted">{item.summary}</p>
                  <p className="text-sm text-theme-text-muted">
                    {item.author && <>{item.author} · </>}
                    <time dateTime={item.updated_at}>{date.format(new Date(item.updated_at))}</time>
                  </p>
                </div>
              </Link>
            );
          })}
        </div>
        <div className="flex flex-wrap justify-center gap-5">
          {cursor && (
            <Link className="underline" href={href({})}>
              {text("Latest articles")}
            </Link>
          )}
          {next && (
            <Link className="underline" rel="next" href={href({ cursor: next })}>
              {text("Older articles")}
            </Link>
          )}
        </div>
        <section className="rounded-2xl bg-theme-band p-6 text-theme-on-band lg:p-10">
          <h2 className="text-3xl italic">{text("Explore the guides")}</h2>
          <ul className="mt-6 grid gap-4 md:grid-cols-3">
            {HUB_KEYS.map((key, index) => (
              <li key={key}>
                <Link
                  className="flex min-h-12 items-center gap-3 border-t border-current/30 py-4 text-lg hover:underline"
                  href={`/${lang}${HUB_ROUTES[key]}`}
                >
                  <span className="text-3xl" aria-hidden>
                    0{index + 1}
                  </span>
                  {text(HUB_LABELS[key])}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      </div>
    </PublicFrame>
  );
}
