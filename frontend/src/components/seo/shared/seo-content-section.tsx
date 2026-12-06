import * as React from "react";

import { cn } from "@/lib/utils";

/** "SEO / Content section" (Figma 1383:2872): an H2 and 120 to 300 words of body copy; `id` is the anchor of the table of contents. */
export function SeoContentSection({ id, heading, children, className }: { id: string; heading: string; children: React.ReactNode; className?: string }) {
  return (
    <section id={id} aria-labelledby={`${id}-title`} className={cn("flex scroll-mt-24 flex-col gap-3.5 text-theme-text", className)}>
      <h2 id={`${id}-title`} className="text-[28px] leading-tight font-normal">
        {heading}
      </h2>
      <div className="flex flex-col gap-4 text-[17px] leading-[1.65] font-light">{children}</div>
    </section>
  );
}
