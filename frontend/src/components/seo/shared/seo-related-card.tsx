/* eslint-disable @next/next/no-img-element */
import * as React from "react";
import Link from "next/link";

import { cn } from "@/lib/utils";
import { Kicker } from "@/components/seo/shared/kicker";
import type { SeoImage } from "@/components/seo/shared/seo-tool-embed";

/** "SEO / Related card" (Figma 1383:2905): a related page with a 16:9 cover, its category, title and one-line excerpt. The whole card is one link. `image` is a topic cover (`topicCoverImage` in data/topic-covers) or the page's own picture. */
export function SeoRelatedCard({ href, category, title, excerpt, image, className }: { href: string; category: string; title: string; excerpt: string; image?: SeoImage; className?: string }) {
  return (
    <Link
      href={href}
      className={cn("group flex w-full max-w-[260px] flex-col gap-2.5 rounded-[3px] focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-theme-text", className)}
    >
      <span className="flex aspect-video w-full items-center justify-center overflow-hidden rounded-[3px] bg-[radial-gradient(ellipse_at_center,#413c2b,#2b271c_50%,#14120d)]">
        {image ? <img src={image.src} alt={image.alt} width={image.width} height={image.height} loading="lazy" className="size-full object-cover" /> : null}
      </span>
      <Kicker as="span">{category}</Kicker>
      <span className="text-lg leading-snug text-theme-text group-hover:underline">{title}</span>
      <span className="text-sm font-light text-theme-text">{excerpt}</span>
    </Link>
  );
}
