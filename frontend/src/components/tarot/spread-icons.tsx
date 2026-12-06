"use client";

import * as React from "react";

import { useI18n } from "@/i18n/i18n-provider";
import { cn } from "@/lib/utils";

/** The tarot spreads that have an icon (Figma "Tarot / Spread layout" 1466:17613). */
export const SPREAD_IDS = ["card-of-the-day", "yes-or-no", "three-cards", "love", "celtic-cross"] as const;
export type SpreadId = (typeof SPREAD_IDS)[number];

/**
 * The spread icons are 160 × 130 line drawings in the site's gold (`currentColor`,
 * 1 px strokes, round caps) made for a dark band: card slots are gold blocks,
 * the one marked slot carries its mark in the band's ink. They flow with the
 * app's icon set (stroke icons that take the text colour), so the colour is
 * set by the parent (`text-theme-accent` by default).
 */
const INK = "var(--sy-theme-text)";
const LABEL = { fontFamily: "var(--font-display)" } as const;

type Slot = { x: number; y: number; w: number; h: number };

function Slots({ slots }: { slots: readonly Slot[] }) {
  return slots.map((slot) => <rect key={`${slot.x}-${slot.y}`} {...slot} rx={2} fill="currentColor" stroke="currentColor" strokeWidth={1} />);
}

function Mark({ x, y, size, children }: { x: number; y: number; size: number; children: React.ReactNode }) {
  return (
    <text x={x} y={y} textAnchor="middle" dominantBaseline="middle" fill={INK} fontSize={size} style={LABEL}>
      {children}
    </text>
  );
}

function Caption({ x, y, size = 7, spacing = 1, children }: { x: number; y: number; size?: number; spacing?: number; children: React.ReactNode }) {
  return (
    <text x={x} y={y} textAnchor="middle" dominantBaseline="middle" fill="currentColor" fontSize={size} letterSpacing={spacing} style={LABEL}>
      {children}
    </text>
  );
}

/** Twelve dots on a circle around the card of the day. */
const DAY_DOTS = Array.from({ length: 12 }, (_, i) => {
  const angle = (i * Math.PI) / 6;
  return { x: 80 + 58 * Math.cos(angle), y: 65 + 58 * Math.sin(angle) };
});

function CardOfTheDay() {
  return (
    <>
      <circle cx={80} cy={65} r={52} fill="none" stroke="currentColor" strokeWidth={0.75} strokeDasharray="2 3" opacity={0.7} />
      {DAY_DOTS.map((dot) => (
        <circle key={`${dot.x}-${dot.y}`} cx={dot.x} cy={dot.y} r={1.25} fill="currentColor" opacity={0.7} />
      ))}
      <Slots slots={[{ x: 61, y: 34, w: 38, h: 62 }]} />
      <Mark x={80} y={65} size={14}>
        ✦
      </Mark>
    </>
  );
}

function YesOrNo() {
  const { text } = useI18n();
  return (
    <>
      <Slots slots={[{ x: 61, y: 34, w: 38, h: 62 }]} />
      <Mark x={80} y={65} size={16}>
        ?
      </Mark>
      <Caption x={26} y={65} size={11} spacing={1.5}>
        {text("YES")}
      </Caption>
      <Caption x={128.5} y={65} size={11} spacing={1.5}>
        {text("NO")}
      </Caption>
      <path d="M50 65h6M104 65h6" stroke="currentColor" strokeWidth={1.5} strokeLinecap="round" />
    </>
  );
}

function ThreeCards() {
  const { text } = useI18n();
  return (
    <>
      <Slots
        slots={[
          { x: 27, y: 30, w: 30, h: 48 },
          { x: 65, y: 30, w: 30, h: 48 },
          { x: 103, y: 30, w: 30, h: 48 },
        ]}
      />
      <Mark x={80} y={54} size={9}>
        {"II"}
      </Mark>
      <path d="M27 98h106" stroke="currentColor" strokeWidth={0.75} strokeLinecap="round" opacity={0.7} />
      {[42, 80, 118].map((x) => (
        <circle key={x} cx={x} cy={98} r={2} fill="currentColor" />
      ))}
      <Caption x={42} y={108}>
        {text("PAST")}
      </Caption>
      <Caption x={86} y={108}>
        {text("NOW")}
      </Caption>
      <Caption x={118} y={108}>
        {text("NEXT")}
      </Caption>
    </>
  );
}

function Love() {
  const { text } = useI18n();
  return (
    <>
      <circle cx={80} cy={75} r={37} fill="none" stroke="currentColor" strokeWidth={0.75} strokeDasharray="2 3" opacity={0.7} />
      <Slots
        slots={[
          { x: 38, y: 66, w: 30, h: 48 },
          { x: 92, y: 66, w: 30, h: 48 },
          { x: 65, y: 10, w: 30, h: 48 },
        ]}
      />
      <Mark x={80} y={34} size={9}>
        {"III"}
      </Mark>
      <Caption x={53} y={122}>
        {text("YOU")}
      </Caption>
      <Caption x={107} y={122}>
        {text("THEM")}
      </Caption>
    </>
  );
}

function CelticCross() {
  return (
    <>
      <Slots
        slots={[
          { x: 50, y: 50, w: 18, h: 29 },
          { x: 50, y: 15, w: 18, h: 29 },
          { x: 50, y: 85, w: 18, h: 29 },
          { x: 22, y: 50, w: 18, h: 29 },
          { x: 78, y: 50, w: 18, h: 29 },
          { x: 124, y: 1, w: 18, h: 29 },
          { x: 124, y: 34, w: 18, h: 29 },
          { x: 124, y: 67, w: 18, h: 29 },
          { x: 124, y: 100, w: 18, h: 29 },
        ]}
      />
      {/* The crossing card lies across the first. */}
      <rect x={44.5} y={55.5} width={29} height={18} rx={2} fill="currentColor" stroke="currentColor" strokeWidth={1} />
      <Mark x={59} y={64.5} size={8}>
        1
      </Mark>
    </>
  );
}

const DRAWINGS: Record<SpreadId, () => React.JSX.Element> = {
  "card-of-the-day": CardOfTheDay,
  "yes-or-no": YesOrNo,
  "three-cards": ThreeCards,
  love: Love,
  "celtic-cross": CelticCross,
};

/**
 * The icon of a tarot spread. Decorative unless `title` is given (then it is
 * an image with that name, already translated).
 */
export function SpreadIcon({ spread, title, className }: { spread: SpreadId; title?: string; className?: string }) {
  const Drawing = DRAWINGS[spread];
  return (
    <svg
      viewBox="0 0 160 130"
      width={160}
      height={130}
      role={title ? "img" : undefined}
      aria-label={title}
      aria-hidden={title ? undefined : true}
      focusable="false"
      data-spread={spread}
      className={cn("h-auto w-40 text-theme-accent", className)}
    >
      <Drawing />
    </svg>
  );
}
