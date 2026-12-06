import * as React from "react";
import Link from "next/link";

import { cn } from "@/lib/utils";

export type BreadcrumbItem = { label: string; /** Full href with the locale; the current page has none. */ href?: string };

/**
 * "SEO / Breadcrumbs" (Figma 1383:2852): "Home / Tarot / Card meanings / current".
 * The last item is the current page. For the BreadcrumbList structured data
 * use `breadcrumbJsonLd` from lib/seo/jsonld with the same trail.
 */
export function SeoBreadcrumbs({ items, label, className }: { items: readonly BreadcrumbItem[]; /** The landmark's name ("Breadcrumb"), translated. */ label: string; className?: string }) {
  return (
    <nav aria-label={label} className={className}>
      <ol className="flex flex-wrap items-center gap-x-2 gap-y-1 text-[13px] font-light text-theme-text-faint">
        {items.map((item, index) => {
          const last = index === items.length - 1;
          return (
            <li key={`${index}-${item.label}`} className="flex items-center gap-2">
              {item.href && !last ? (
                <Link href={item.href} className="rounded-sm underline-offset-2 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text">
                  {item.label}
                </Link>
              ) : (
                <span aria-current={last ? "page" : undefined} className={cn(last && "text-theme-text-muted")}>
                  {item.label}
                </span>
              )}
              {last ? null : <span aria-hidden>/</span>}
            </li>
          );
        })}
      </ol>
    </nav>
  );
}
