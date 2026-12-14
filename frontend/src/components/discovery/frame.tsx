import type { ReactNode } from "react";
import { PublicFrame } from "@/components/layout/public-frame";

export function DiscoveryFrame({ title, intro, children }: { title: string; intro: string; children: ReactNode }) {
  return (
    <PublicFrame mainClassName="wellness-bg px-4 py-10 sm:px-8 lg:py-20">
      <div className="mx-auto grid max-w-5xl gap-8 [overflow-wrap:anywhere] lg:gap-12">
        <header className="mx-auto grid max-w-2xl justify-items-center gap-4 text-center">
          <h1 className="font-serif text-4xl leading-tight lg:text-6xl">{title}</h1>
          <p className="text-lg text-theme-text-muted">{intro}</p>
        </header>
        {children}
      </div>
    </PublicFrame>
  );
}
