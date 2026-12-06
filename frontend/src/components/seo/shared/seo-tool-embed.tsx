/* eslint-disable @next/next/no-img-element */
import * as React from "react";
import { useId } from "react";

import { cn } from "@/lib/utils";
import { Kicker } from "@/components/seo/shared/kicker";
import { SeoButton } from "@/components/seo/shared/seo-button";

export type SeoImage = { src: string; alt: string; width: number; height: number };

/**
 * "SEO / Tool embed" (Figma 1383:2889) and its mobile variant (1389:6608):
 * a free tool announced inside an article. One component: the preview sits
 * beside the text from `md`, above it (stacked, centred) on phones.
 */
export function SeoToolEmbed({
  kicker,
  title,
  description,
  cta,
  image,
  className,
}: {
  /** "FREE TOOL", translated. */
  kicker: string;
  title: string;
  description: string;
  cta: { label: string; href: string };
  image?: SeoImage;
  className?: string;
}) {
  const id = useId();
  return (
    <aside aria-labelledby={id} className={cn("flex flex-col items-start gap-6 rounded-[3px] border border-theme-border bg-theme-surface p-6 md:flex-row md:items-center", className)}>
      <div className="flex h-[150px] w-full shrink-0 items-center justify-center overflow-hidden rounded-[3px] bg-[radial-gradient(ellipse_at_center,#413c2b,#2b271c_50%,#14120d)] md:size-[140px]">
        {image ? <img src={image.src} alt={image.alt} width={image.width} height={image.height} loading="lazy" className="size-full object-contain" /> : null}
      </div>
      <div className="flex min-w-0 flex-1 flex-col items-center gap-2.5 text-center">
        <Kicker>{kicker}</Kicker>
        <p id={id} className="text-[22px] leading-tight text-theme-text">
          {title}
        </p>
        <p className="text-[15px] font-light text-theme-text">{description}</p>
        <SeoButton href={cta.href}>{cta.label}</SeoButton>
      </div>
    </aside>
  );
}
