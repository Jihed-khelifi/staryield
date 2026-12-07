"use client";

import { useRenderedImage } from "@/lib/share/use-rendered-image";
import { renderShareCard } from "@/lib/share/render-card";
import type { ShareCardSpec } from "@/lib/share/card-spec";

export type { ShareImageState } from "@/lib/share/use-rendered-image";

/** The calculator share card's image (see `useRenderedImage`). */
export function useShareImage(spec: ShareCardSpec, active: boolean, render: (spec: ShareCardSpec) => Promise<Blob> = renderShareCard) {
  return useRenderedImage(spec, active, render);
}
