import { DiscoveryFrame } from "@/components/discovery/frame";
import { CardReading } from "@/components/discovery/card-reading";
import { TAROT_DECK } from "@/data/tarot-deck";
import { meaning } from "@/content/seo/tarot/meaning";
import { spreadKey, spreads } from "@/lib/tarot-reading";
import { discoveryCopy, discoveryMetadata, type DiscoveryProps } from "@/lib/seo/discovery";

export const generateMetadata = discoveryMetadata("tarot-reading");
export default async function Reading(props: DiscoveryProps & { searchParams: Promise<{ spread?: string }> }) {
  const { lang, text } = await discoveryCopy(props);
  const key = spreadKey((await props.searchParams).spread);
  const spread = spreads[key];
  return (
    <DiscoveryFrame title={text(spread.name)} intro={text("Think of a question, shuffle the deck and choose your cards.")}>
      <CardReading key={key} spread={key} cards={TAROT_DECK.map((c) => meaning(c, lang, text))} />
    </DiscoveryFrame>
  );
}
