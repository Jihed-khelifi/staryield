import type { Locale } from "@/i18n/config";
import type { BriefBlock, CreatorBrief } from "@/content/partners/brief";
import { CopyButton, Kicker, PortalCard } from "@/components/partners/ui";

function Block({ block, copyLabel }: { block: BriefBlock; copyLabel: string }) {
  switch (block.type) {
    case "p":
      return <p className="text-[15px] leading-[1.6] text-theme-text">{block.text}</p>;
    case "ul":
      return (
        <ul className="m-0 grid list-disc gap-1.5 pl-5 text-[15px] leading-[1.55] text-theme-text marker:text-theme-accent">
          {block.items.map((item) => (
            <li key={item}>{item}</li>
          ))}
        </ul>
      );
    case "ol":
      return (
        <ol className="m-0 grid list-decimal gap-1.5 pl-5 text-[15px] leading-[1.55] text-theme-text marker:text-theme-accent">
          {block.items.map((item) => (
            <li key={item}>{item}</li>
          ))}
        </ol>
      );
    case "example":
      return (
        <figure className="m-0 grid gap-2 rounded-[6px] bg-theme-surface-2 p-4" data-testid="brief-example">
          <figcaption className="font-display text-[11px] tracking-[1.2px] text-theme-text-faint uppercase">{block.label}</figcaption>
          <blockquote className="m-0 text-[15px] leading-[1.55] text-theme-text italic">{block.text}</blockquote>
          <CopyButton value={block.text} label={copyLabel} className="justify-self-start" />
        </figure>
      );
  }
}

/**
 * `/partners/brief`: the creator brief (what to post, disclosure rules, what not to claim), rendered on the server from
 * `src/content/partners/brief` in the page's language. Only the copy buttons of the examples are client code.
 */
export function BriefPage({ brief, locale, labels }: { brief: CreatorBrief; locale: Locale; labels: { contents: string; updated: string; copy: string } }) {
  const updated = new Intl.DateTimeFormat(locale, { dateStyle: "long", timeZone: "UTC" }).format(new Date(`${brief.lastUpdated}T12:00:00Z`));
  return (
    <>
      <header className="grid gap-2">
        <Kicker>{brief.title}</Kicker>
        <h1 className="text-[28px] leading-[1.15] text-theme-text sm:text-[34px]">{brief.title}</h1>
        <p className="max-w-[65ch] text-[15px] leading-[1.55] font-light text-theme-text-muted">{brief.summary}</p>
        <p className="text-xs text-theme-text-faint italic">
          {labels.updated} <time dateTime={brief.lastUpdated}>{updated}</time>
        </p>
      </header>
      <nav aria-label={labels.contents} className="rounded-[6px] border border-theme-border bg-theme-surface p-4" data-testid="brief-contents">
        <p className="mb-2 font-display text-[11px] tracking-[1.2px] text-theme-text-faint uppercase">{labels.contents}</p>
        <ol className="m-0 grid list-decimal gap-1 pl-5 text-[15px] marker:text-theme-accent sm:grid-cols-2">
          {brief.sections.map((section) => (
            <li key={section.id}>
              <a href={`#${section.id}`} className="text-theme-text underline decoration-theme-accent underline-offset-2">
                {section.title}
              </a>
            </li>
          ))}
        </ol>
      </nav>
      <div className="grid gap-4 lg:grid-cols-1">
        {brief.sections.map((section) => (
          <PortalCard key={section.id} id={section.id} aria-labelledby={`${section.id}-title`} className="grid scroll-mt-24 gap-3">
            <h2 id={`${section.id}-title`} className="text-2xl leading-tight text-theme-text">
              {section.title}
            </h2>
            {section.blocks.map((block, index) => (
              <Block key={index} block={block} copyLabel={labels.copy} />
            ))}
          </PortalCard>
        ))}
      </div>
    </>
  );
}
