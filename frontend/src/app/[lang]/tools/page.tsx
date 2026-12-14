import Link from "next/link";
import { ArrowUpRight } from "lucide-react";
import { DiscoveryFrame } from "@/components/discovery/frame";
import { TOOLS_GROUPS, TOOLS_FOOTER } from "@/config/navigation";
import { discoveryCopy, discoveryMetadata, type DiscoveryProps } from "@/lib/seo/discovery";

export const generateMetadata = discoveryMetadata("tools");
export default async function ToolsPage(props: DiscoveryProps) {
  const { lang, text } = await discoveryCopy(props);
  return (
    <DiscoveryFrame title={text("Free Tools")} intro={text(TOOLS_FOOTER.note)}>
      {TOOLS_GROUPS.map((group) => (
        <section key={group.id} className="grid gap-4">
          <h2 className="text-sm tracking-widest text-theme-text-muted">{text(group.label)}</h2>
          <div className="grid gap-4 md:grid-cols-3">
            {group.items.map((item) => {
              const target = item.target ?? item.subLinks?.find((link) => link.target.type === "path")?.target;
              if (target?.type !== "path") return null;
              return (
                <Link
                  href={`/${lang}${target.path}`}
                  key={item.id}
                  className="sy-card flex min-w-0 flex-col gap-3 hover:border-theme-accent"
                >
                  <h3 className="flex justify-between gap-3 text-2xl italic">
                    {text(item.label)}
                    <ArrowUpRight aria-hidden className="size-5 shrink-0" />
                  </h3>
                  <p className="text-theme-text-muted">{text(item.description)}</p>
                </Link>
              );
            })}
          </div>
        </section>
      ))}
      <Link href={`/${lang}/tarot`} className="justify-self-center text-lg underline">{text("Free tarot readings")}</Link>
      <Link href={`/${lang}/start`} className="justify-self-center text-lg underline">
        {text("Help me choose")}
      </Link>
    </DiscoveryFrame>
  );
}
