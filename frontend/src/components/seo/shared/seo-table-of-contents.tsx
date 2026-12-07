import * as React from "react";

import { cn } from "@/lib/utils";
import { Kicker } from "@/components/seo/shared/kicker";

export type TocItem = { id: string; label: string };

/**
 * "SEO / Table of contents" (Figma 1383:2864): built from the page's H2s
 * (each `id` is a section id). A disclosure that starts open: on phones it
 * collapses, from md up its heading is not interactive and the box is meant
 * to be sticky (pass `md:sticky md:top-6` in `className`).
 */
export function SeoTableOfContents({ label, items, className }: { /** "ON THIS PAGE", translated. */ label: string; items: readonly TocItem[]; className?: string }) {
  if (items.length === 0) return null;
  return (
    <details open className={cn("group rounded-[3px] border border-theme-border p-6", className)}>
      <summary className="cursor-pointer list-none outline-offset-4 focus-visible:outline-2 focus-visible:outline-theme-text md:pointer-events-none md:cursor-default [&::-webkit-details-marker]:hidden">
        <Kicker as="span" className="block">
          {label}
        </Kicker>
      </summary>
      <nav aria-label={label}>
        <ul className="mt-2.5 flex flex-col gap-2.5">
          {items.map((item) => (
            <li key={item.id} className="flex gap-2 text-[15px] text-theme-text">
              <span aria-hidden>·</span>
              <a href={`#${item.id}`} className="rounded-sm hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text">
                {item.label}
              </a>
            </li>
          ))}
        </ul>
      </nav>
    </details>
  );
}
