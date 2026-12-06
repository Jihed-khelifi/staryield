import * as React from "react";

import { cn } from "@/lib/utils";
import { Kicker } from "@/components/seo/shared/kicker";

/** "SEO / Reader quote" (Figma 1383:2884): an advisor's words. Advisors stay faceless: a pen name only, never a photo. */
export function SeoReaderQuote({ label, quote, author, className }: { /** "FROM A STARYIELD READER", translated. */ label: string; quote: string; /** "{pen name}, staryield reader", translated. */ author: string; className?: string }) {
  return (
    <figure className={cn("flex flex-col gap-3 rounded-[3px] bg-theme-accent-soft px-8 py-7", className)}>
      <Kicker>{label}</Kicker>
      <blockquote className="text-xl leading-[1.45] text-theme-text italic">&ldquo;{quote}&rdquo;</blockquote>
      <figcaption className="text-sm font-light text-theme-text">{author}</figcaption>
    </figure>
  );
}
