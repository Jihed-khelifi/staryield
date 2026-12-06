import * as React from "react";

import { cn } from "@/lib/utils";

/** The small Castellar capitals above a heading ("QUICK ANSWER", "FREE TOOL"). The caller passes it in its final case and language. */
export function Kicker({ children, className, as: Tag = "p", id }: { children: React.ReactNode; className?: string; as?: "p" | "h2" | "h3" | "span"; id?: string }) {
  return (
    <Tag id={id} className={cn("font-display text-xs tracking-[1px] text-theme-text-faint uppercase", className)}>
      {children}
    </Tag>
  );
}
