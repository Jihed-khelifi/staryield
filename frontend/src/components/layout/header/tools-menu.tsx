"use client";

import * as React from "react";
import Link from "next/link";
import { ChevronDown } from "lucide-react";

import { TOOLS_FOOTER, TOOLS_GROUPS, TOOLS_PROMO, type ToolItem, type ToolSubLink } from "@/config/navigation";
import { useI18n } from "@/i18n/i18n-provider";
import { useSignupFreeMinutes } from "@/lib/site-config/site-config-provider";
import { useSession } from "@/lib/auth/session-provider";
import { cn } from "@/lib/utils";
import { targetHref } from "@/components/layout/header/nav-href";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";

const KICKER = "font-display text-[11px] tracking-[1.2px] text-theme-text-muted";
const FOCUS = "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text";

type PanelProps = {
  /** "columns" is the desktop dropdown; "stacked" the list inside the phone menu. */
  layout: "columns" | "stacked";
  onNavigate?: () => void;
};

function useToolsHref() {
  const { locale } = useI18n();
  const { status } = useSession();
  const signedIn = status === "authenticated";
  return React.useCallback((target: Parameters<typeof targetHref>[0]) => targetHref(target, locale, signedIn), [locale, signedIn]);
}

function useOfferMinutes() {
  const { status } = useSession();
  const minutes = useSignupFreeMinutes();
  return status === "anonymous" ? minutes : 0;
}

function SubLinks({ links, onNavigate }: { links: readonly ToolSubLink[]; onNavigate?: () => void }) {
  const { text } = useI18n();
  const href = useToolsHref();
  const minutes = useOfferMinutes();
  const live = links.flatMap((link) => {
    const to = href(link.target);
    return to ? [{ link, to }] : [];
  });
  if (live.length === 0) return null;
  return (
    <ul className="mt-1.5 flex flex-col gap-1.5 border-l border-theme-accent pl-3 pt-2">
      {live.map(({ link, to }) => (
        <li key={link.id}>
          <Link href={to} onClick={onNavigate} className={cn("flex items-center gap-2 rounded-sm text-[15px] text-theme-text hover:underline", FOCUS)}>
            {text(link.label)}
            {link.badge && minutes > 0 ? <span className="rounded-full bg-theme-amber px-2 py-0.5 text-[11px] font-medium text-theme-on-accent">{text(link.badge, { value0: minutes })}</span> : null}
          </Link>
        </li>
      ))}
    </ul>
  );
}

function Item({ item, compact, onNavigate }: { item: ToolItem; compact: boolean; onNavigate?: () => void }) {
  const { text } = useI18n();
  const href = useToolsHref();
  const to = item.target ? href(item.target) : null;
  const body = (
    <>
      <span className="font-medium text-[16px] text-theme-text">{text(item.label)}</span>
      {compact ? null : <span className="block text-[13px] leading-[1.4] font-light text-theme-text-muted">{text(item.description)}</span>}
    </>
  );
  const box = "flex flex-col gap-0.5 rounded-[4px] px-3 py-2.5 text-left";
  // A parent without its own page ("tarot reading") is a heading for its sub-links.
  const subLinks = item.subLinks ? <SubLinks links={item.subLinks} onNavigate={onNavigate} /> : null;
  if (item.subLinks && !to) {
    // Nothing to show when none of its sub-links has a page.
    const hasLive = item.subLinks.some((link) => href(link.target));
    if (!hasLive) return null;
  }
  return (
    <li>
      {to ? (
        <Link href={to} onClick={onNavigate} className={cn(box, "hover:bg-theme-accent-soft", FOCUS)}>
          {body}
        </Link>
      ) : (
        <div className={box}>{body}{subLinks}</div>
      )}
      {to ? subLinks : null}
    </li>
  );
}

/** The tools list: the two groups, the live advisors card and the footer row. */
export function ToolsMenuPanel({ layout, onNavigate }: PanelProps) {
  const { text } = useI18n();
  const href = useToolsHref();
  const minutes = useOfferMinutes();
  const promoHref = href(TOOLS_PROMO.target);
  const allToolsHref = href(TOOLS_FOOTER.allToolsTarget);
  const stacked = layout === "stacked";
  return (
    <div className={cn("flex flex-col", stacked ? "gap-4" : "gap-5")} data-testid="tools-menu">
      <div className={cn(stacked ? "flex flex-col gap-4" : "grid grid-cols-[236px_236px_minmax(0,1fr)] gap-7")}>
        {TOOLS_GROUPS.map((group) => (
          <section key={group.id} aria-labelledby={`tools-group-${group.id}-${layout}`} className="flex flex-col gap-1">
            <h3 id={`tools-group-${group.id}-${layout}`} className={cn(KICKER, "mb-1.5")}>
              {text(group.label)}
            </h3>
            <ul className="flex flex-col">
              {group.items.map((item) => (
                <Item key={item.id} item={item} compact={stacked} onNavigate={onNavigate} />
              ))}
            </ul>
          </section>
        ))}
        {!stacked && promoHref ? (
          <aside aria-label={text(TOOLS_PROMO.kicker)} className="flex flex-col gap-2.5 self-start rounded-[6px] bg-theme-band p-5 text-theme-on-band">
            <p className="font-display text-[11px] tracking-[1.2px]">{text(TOOLS_PROMO.kicker)}</p>
            <p className="text-[22px] leading-[1.2]">{minutes > 0 ? text(TOOLS_PROMO.title, { value0: minutes }) : text("Our Advisors")}</p>
            <p className="text-sm leading-[1.4] font-light">{text(TOOLS_PROMO.body)}</p>
            <Button asChild variant="primary" size="s" className="w-full">
              <Link href={promoHref} onClick={onNavigate}>
                {text(TOOLS_PROMO.cta)}
              </Link>
            </Button>
          </aside>
        ) : null}
      </div>
      {!stacked ? (
        <>
          <div className="h-px w-full bg-theme-accent" aria-hidden />
          <div className="flex items-start justify-between gap-4">
            {allToolsHref ? (
              <Button asChild variant="text" size="s">
                <Link href={allToolsHref} onClick={onNavigate}>
                  {text(TOOLS_FOOTER.allTools)}
                </Link>
              </Button>
            ) : (
              <span />
            )}
            <p className="text-[13px] text-theme-text-muted italic">{text(TOOLS_FOOTER.note)}</p>
          </div>
        </>
      ) : null}
    </div>
  );
}

/** "Tools" in the desktop nav: a button that opens the tools panel under it. */
export function ToolsMenu({ active = false }: { active?: boolean }) {
  const { text } = useI18n();
  const [open, setOpen] = React.useState(false);
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <button
          type="button"
          data-testid="tools-trigger"
          aria-current={active ? "page" : undefined}
          className={cn("group/tools flex items-center gap-1 rounded-sm text-[15px] font-medium text-theme-text", FOCUS)}
        >
          {text("Tools")}
          <ChevronDown aria-hidden size={14} className="transition-transform group-data-[state=open]/tools:rotate-180 motion-reduce:transition-none" />
        </button>
      </PopoverTrigger>
      <PopoverContent
        align="center"
        sideOffset={14}
        className="w-[min(820px,calc(100vw-1.5rem))] rounded-[6px] border border-theme-accent px-8 py-7 shadow-[0_18px_22px_rgba(21,16,11,0.14)]"
        style={{
          backgroundColor: "var(--sy-theme-bg)",
          backgroundImage:
            "linear-gradient(90deg, var(--sy-theme-cover-bg), var(--sy-theme-cover-bg)), linear-gradient(113deg, rgba(224,213,195,0.12) 1.4%, rgba(193,187,169,0.12) 89.9%)",
        }}
        aria-label={text("Tools")}
      >
        <ToolsMenuPanel layout="columns" onNavigate={() => setOpen(false)} />
      </PopoverContent>
    </Popover>
  );
}
