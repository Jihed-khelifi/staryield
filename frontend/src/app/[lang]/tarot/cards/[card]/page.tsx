import Link from "next/link";
import { notFound } from "next/navigation";
import { DiscoveryFrame } from "@/components/discovery/frame";
import { discoveryCopy } from "@/lib/seo/discovery";
import { findTarotCard } from "@/data/tarot-deck";
import { meaning } from "@/content/seo/tarot/meaning";
import { pageMetadata } from "@/lib/seo/site";
type Props = { params: Promise<{ lang: string; card: string }> };
async function load(props: Props) {
  const { lang, text } = await discoveryCopy(props);
  const card = findTarotCard((await props.params).card);
  if (!card) notFound();
  return { lang, text, card, copy: meaning(card, lang, text) };
}
export async function generateMetadata(props: Props) {
  const { lang, card, copy, text } = await load(props);
  return pageMetadata({
    locale: lang,
    route: "/tarot/cards/" + card.id,
    title: copy.name + " · " + text("Tarot card meanings"),
    description: copy.upright,
    image: { url: card.image },
    imageAlt: copy.name,
  });
}
export default async function Card(props: Props) {
  const { lang, card, copy, text } = await load(props);
  return (
    <DiscoveryFrame title={copy.name} intro={copy.keywords}>
      <article className="mx-auto grid max-w-3xl items-center gap-6 md:grid-cols-[200px_1fr]">
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img className="mx-auto w-40 rounded-lg shadow-lg md:w-full" src={card.image} alt={copy.name} width="330" height="546" />
        <div className="sy-card grid gap-4">
          <h2 className="text-2xl italic">{text("Upright")}</h2>
          <p>{copy.upright}</p>
          <h2 className="text-2xl italic">{text("Reversed")}</h2>
          <p>{copy.reversed}</p>
          {card.arcana === "major" && (
            <Link className="underline" href={`/${lang}/tarot-birth-card/${card.id}`}>
              {text("Explore this card")}
            </Link>
          )}
        </div>
      </article>
      <nav className="flex flex-wrap justify-center gap-6 underline">
        <Link href={`/${lang}/tarot/cards`}>{text("All 78 cards")}</Link>
        <Link href={`/${lang}/tarot`}>{text("Choose a spread")}</Link>
        <Link href={`/${lang}/start`}>{text("Find your first reading")}</Link>
      </nav>
    </DiscoveryFrame>
  );
}
