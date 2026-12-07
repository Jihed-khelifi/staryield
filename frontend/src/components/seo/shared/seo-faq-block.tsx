import * as React from "react";
import { useId } from "react";

import { cn } from "@/lib/utils";
import type { FaqItem } from "@/lib/seo/jsonld";
import { faqJsonLd } from "@/lib/seo/jsonld";
import { JsonLd } from "@/lib/seo/json-ld";
import { Kicker } from "@/components/seo/shared/kicker";

/**
 * "SEO / FAQ block" (Figma 1383:2911): "FAQ", a heading and the questions as
 * disclosures (native <details>: no JavaScript, the answers stay in the
 * HTML). `items` also become the page's FAQPage structured data, so what
 * search engines read is exactly what the page shows (answers are plain text
 * or inline markup of `lib/seo/jsonld`'s `plainText`).
 */
export function SeoFaqBlock({
  kicker,
  heading,
  items,
  structuredData = true,
  className,
}: {
  /** "FAQ", translated. */
  kicker: string;
  heading: string;
  items: readonly FaqItem[];
  /** Emit the FAQPage JSON-LD (default). Turn off when the page already emits it. */
  structuredData?: boolean;
  className?: string;
}) {
  const id = useId();
  if (items.length === 0) return null;
  return (
    <section aria-labelledby={id} className={cn("flex flex-col text-theme-text", className)}>
      {structuredData ? <JsonLd data={faqJsonLd([...items])} /> : null}
      <div className="flex flex-col gap-2 pb-4">
        <Kicker>{kicker}</Kicker>
        <h2 id={id} className="text-[28px] leading-tight font-normal">
          {heading}
        </h2>
      </div>
      {items.map((item) => (
        <details key={item.q} className="group border-t border-theme-border py-4.5">
          <summary className="flex cursor-pointer list-none items-center gap-3 rounded-sm text-lg outline-offset-4 focus-visible:outline-2 focus-visible:outline-theme-text [&::-webkit-details-marker]:hidden">
            <span className="min-w-0 flex-1">{item.q}</span>
            <span aria-hidden className="text-[22px] group-open:hidden">
              +
            </span>
            <span aria-hidden className="hidden text-[22px] group-open:inline">
              −
            </span>
          </summary>
          <p className="pt-2.5 text-[15px] leading-[1.65] font-light">{item.a}</p>
        </details>
      ))}
    </section>
  );
}
