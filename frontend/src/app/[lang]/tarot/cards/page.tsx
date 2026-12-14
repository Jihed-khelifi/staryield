import { DiscoveryFrame } from "@/components/discovery/frame";
import { TarotIndex } from "@/components/discovery/tarot-index";
import { discoveryCopy, discoveryMetadata, type DiscoveryProps } from "@/lib/seo/discovery";
export const generateMetadata = discoveryMetadata("tarot/cards");
export default async function Cards(props: DiscoveryProps) {
  const { text } = await discoveryCopy(props);
  return (
    <DiscoveryFrame title={text("Tarot card meanings")} intro={text("Upright and reversed interpretations for all 78 cards.")}>
      <TarotIndex />
    </DiscoveryFrame>
  );
}
