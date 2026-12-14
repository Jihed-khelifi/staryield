import Link from "next/link";
import { DiscoveryFrame } from "@/components/discovery/frame";
import { TarotIndex } from "@/components/discovery/tarot-index";
import { discoveryCopy, discoveryMetadata, type DiscoveryProps } from "@/lib/seo/discovery";
import { spreads } from "@/lib/tarot-reading";
import { TAROT_CARD_BACK } from "@/data/tarot-deck";

export const generateMetadata = discoveryMetadata("tarot");
export default async function Tarot(props: DiscoveryProps) {
  const { lang, text } = await discoveryCopy(props);
  return (
    <DiscoveryFrame title={text("Free tarot readings")} intro={text("Choose a spread")}>
      <div className="flex flex-wrap justify-center gap-3">
        {Object.entries(spreads).map(([key, spread]) => (
          <Link
            href={`/${lang}/tarot-reading?spread=${key}`}
            key={key}
            className="flex w-[calc(50%-6px)] flex-col gap-2 rounded-xl bg-theme-surface p-3 text-center shadow-sm hover:shadow-md md:w-[30%]"
          >
            <div className="flex h-28 items-center justify-center rounded-lg bg-theme-band">
              {spread.positions.slice(0, 3).map((pos, i) => (
                /* eslint-disable-next-line @next/next/no-img-element */
                <img
                  key={pos}
                  src={TAROT_CARD_BACK.image}
                  alt=""
                  className="h-16 max-w-[32%] object-contain"
                  style={{ rotate: spread.positions.length === 1 ? "0deg" : (i - 1) * 7 + "deg" }}
                />
              ))}
            </div>
            <span className="text-lg">{text(spread.name)}</span>
            <span className="text-sm text-theme-text-muted">
              {spread.positions.length === 1 ? text("1 card") : text("{count} cards", { count: spread.positions.length })}
            </span>
          </Link>
        ))}
      </div>
      <TarotIndex majorOnly />
      <Link className="text-center underline" href={`/${lang}/start`}>
        {text("Find your first reading")}
      </Link>
    </DiscoveryFrame>
  );
}
