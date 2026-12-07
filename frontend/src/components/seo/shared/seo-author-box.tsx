/* eslint-disable @next/next/no-img-element */
import * as React from "react";
import Link from "next/link";

import { cn } from "@/lib/utils";

/**
 * "SEO / Author box" (Figma 1383:2935): the pen name and a two-line bio of the
 * advisor who wrote the page. Faceless by design: an illustration disc (or the
 * given artwork), never a photo.
 */
export function SeoAuthorBox({ name, bio, more, avatar, className }: { name: string; bio: string; more?: { label: string; href: string }; avatar?: { src: string; width: number; height: number }; className?: string }) {
  return (
    <aside className={cn("flex items-center gap-4 rounded-[3px] border border-theme-border p-5", className)}>
      <span className="flex size-14 shrink-0 items-center justify-center overflow-hidden rounded-full bg-theme-surface-2">
        {avatar ? <img src={avatar.src} alt="" width={avatar.width} height={avatar.height} loading="lazy" className="size-full object-cover" /> : null}
      </span>
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <p className="text-[17px] font-medium text-theme-text">{name}</p>
        <p className="text-sm font-light text-theme-text">{bio}</p>
        {more ? (
          <Link href={more.href} className="w-fit rounded-sm text-[13px] text-theme-accent-strong hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text">
            {more.label}
          </Link>
        ) : null}
      </div>
    </aside>
  );
}
