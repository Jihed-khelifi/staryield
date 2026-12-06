import * as React from "react";

import { cn } from "@/lib/utils";

/** "SEO / Keyword chips" (Figma 1383:2854): the page's keywords as outlined pills. */
export function SeoKeywordChips({ keywords, label, className }: { keywords: readonly string[]; /** The list's accessible name, translated. */ label: string; className?: string }) {
  if (keywords.length === 0) return null;
  return (
    <ul aria-label={label} className={cn("flex flex-wrap gap-2", className)}>
      {keywords.map((keyword) => (
        <li key={keyword} className="rounded-full border border-theme-border px-3.5 py-1.5 text-[13px] text-theme-text">
          {keyword}
        </li>
      ))}
    </ul>
  );
}
