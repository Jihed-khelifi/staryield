import * as React from "react";
import { useId } from "react";

import { cn } from "@/lib/utils";
import { Kicker } from "@/components/seo/shared/kicker";

/** "SEO / Quick answer" (Figma 1383:2861): the two-sentence answer to the page's question, boxed so a search engine can lift it as a snippet. */
export function SeoQuickAnswer({ label, children, className }: { /** "QUICK ANSWER", translated. */ label: string; children: React.ReactNode; className?: string }) {
  const id = useId();
  return (
    <section aria-labelledby={id} className={cn("flex flex-col gap-2.5 rounded-[3px] border border-theme-accent bg-theme-surface p-6", className)}>
      <Kicker id={id} as="h2">
        {label}
      </Kicker>
      <p className="text-[17px] leading-normal text-theme-text">{children}</p>
    </section>
  );
}
