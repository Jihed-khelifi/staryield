"use client";

import * as React from "react";
import Link from "next/link";

import { useI18n } from "@/i18n/i18n-provider";
import { cn } from "@/lib/utils";
import { SunLogo } from "@/components/brand/sun-logo";
import { ToolsMenu } from "@/components/layout/header/tools-menu";

const FOCUS = "focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-theme-text";

/** An entry of the desktop navigation: a link, or the tools dropdown of the public header. */
export type HeaderNavEntry =
  | { type: "link"; id: string; label: string; href: string; active: boolean }
  | { type: "tools"; active: boolean };

/** How wide the header's content may grow (Figma dev guide §2): the site header 1440 incl. 80 px padding, the partner portals 1328. */
export type HeaderWidth = "site" | "portal";

const WIDTHS: Record<HeaderWidth, string> = {
  site: "max-w-[1440px] lg:px-20",
  portal: "max-w-[1328px] lg:px-14",
};

/** The Staryield sun and wordmark, linking home; `tag` adds the small pill after it (the creator header's "partner"). */
export function HeaderBrand({ href, tag }: { href: string; tag?: string }) {
  const { text } = useI18n();
  return (
    <div className="flex min-w-0 items-center gap-2.5">
      <Link href={href} className={cn("flex min-w-0 items-center gap-2 rounded-sm lg:gap-3", FOCUS)} data-testid="header-brand">
        {/* Figma: 27 px on desktop, 22 px on the phone header (the global .sun-logo rule is 25 px). */}
        <SunLogo className="!size-[22px] lg:!size-[27px]" />
        <span className="truncate font-display text-[14px] tracking-[0.7px] text-theme-text uppercase lg:text-[22px]">{text("Staryield")}</span>
      </Link>
      {tag ? <span className="rounded-full border border-theme-accent/20 px-2 py-0.5 text-xs text-theme-accent italic">{tag}</span> : null}
    </div>
  );
}

/** The desktop navigation row. */
export function HeaderNav({ entries, label, collapse = true }: { entries: readonly HeaderNavEntry[]; label: string; /** true: hidden below lg (the menu button replaces it); false: a scrollable row of its own under the bar. */ collapse?: boolean }) {
  return (
    <nav
      aria-label={label}
      className={cn(
        "items-center gap-9 max-xl:gap-6",
        collapse ? "hidden lg:flex" : "order-last flex basis-full gap-6 overflow-x-auto pb-1 lg:order-none lg:basis-auto lg:overflow-visible lg:pb-0",
      )}
      data-testid="header-nav"
    >
      {entries.map((entry) =>
        entry.type === "tools" ? (
          <ToolsMenu key="tools" active={entry.active} />
        ) : (
          <Link
            key={entry.id}
            href={entry.href}
            aria-current={entry.active ? "page" : undefined}
            className={cn(
              "border-b-2 py-1.5 text-[15px] whitespace-nowrap text-theme-text",
              FOCUS,
              entry.active ? "border-theme-amber font-semibold" : "border-transparent font-medium",
            )}
          >
            {entry.label}
          </Link>
        ),
      )}
    </nav>
  );
}

/**
 * The frame every site header shares (Figma "Navigation / Header" 1283:3516 and
 * "Navigation / Header / Creator" 1481:11543): a full-bleed bar whose row is
 * centred up to `width`, with the brand, the navigation and the actions. Which
 * header it is - public, creator, ... - is only a matter of what is passed in.
 * Below `lg` the navigation collapses (`HeaderNav collapse`) into the menu button.
 */
export function HeaderChrome({
  width,
  brand,
  nav,
  actions,
  banner,
  className,
}: {
  width: HeaderWidth;
  brand: React.ReactNode;
  nav: React.ReactNode;
  actions: React.ReactNode;
  /** Promo bar above the row, full-bleed. */
  banner?: React.ReactNode;
  className?: string;
}) {
  return (
    <>
      {banner}
      <header className={cn("global-header w-full border-b border-theme-accent bg-theme-bg text-theme-text", className)} data-testid="site-header" data-width={width}>
        <div className={cn("mx-auto flex min-h-[68px] w-full flex-wrap items-center justify-between gap-x-4 px-4 lg:py-[22px]", WIDTHS[width])}>
          {brand}
          {nav}
          <div className="header-actions">{actions}</div>
        </div>
      </header>
    </>
  );
}
