"use client";

/**
 * Building blocks of the partner portal (Figma 1481:11541): the cards, kickers, pills, tracks and form fields every
 * portal page is made of. Theme tokens only (src/app/theme-tokens.css), light mode.
 */
import * as React from "react";
import { Check, Copy } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import { copyText } from "@/lib/referrals/share";
import { percentOf } from "@/lib/creators/format";
import { cn } from "@/lib/utils";
import { announce } from "@/components/feedback/live-region";

export const COPIED_MS = 2500;

/** A white-ish card on the page (18 px padding, 6 px corners). */
export function PortalCard({
  as: Tag = "section",
  tone = "default",
  className,
  children,
  ...rest
}: React.HTMLAttributes<HTMLElement> & { as?: "section" | "div" | "article" | "li"; tone?: "default" | "accent" }) {
  return (
    <Tag
      className={cn(
        "rounded-[6px] border bg-theme-surface p-[18px]",
        tone === "accent" ? "border-theme-accent" : "border-theme-border",
        className,
      )}
      {...rest}
    >
      {children}
    </Tag>
  );
}

/** The small spaced capitals above a block ("MY LINK & CODE"). */
export function Kicker({ children, className, as: Tag = "p" }: { children: React.ReactNode; className?: string; as?: "p" | "h2" | "h3" | "span" }) {
  return <Tag className={cn("font-display text-[11px] tracking-[1.2px] text-theme-text-faint uppercase", className)}>{children}</Tag>;
}

/** A serif block title ("your funnel"). */
export function CardTitle({ children, className, id }: { children: React.ReactNode; className?: string; id?: string }) {
  return (
    <h2 id={id} className={cn("text-xl leading-tight font-normal text-theme-text", className)}>
      {children}
    </h2>
  );
}

/** Page heading: kicker, big serif title and an intro line. */
export function PageHeading({ kicker, title, intro }: { kicker: string; title: string; intro?: string }) {
  return (
    <header className="grid gap-2">
      <Kicker>{kicker}</Kicker>
      <h1 className="text-[28px] leading-[1.15] font-normal text-theme-text sm:text-[34px]">{title}</h1>
      {intro ? <p className="max-w-[60ch] text-[15px] leading-[1.5] font-light text-theme-text-muted">{intro}</p> : null}
    </header>
  );
}

export type PillTone = "success" | "pending" | "danger" | "info" | "neutral";

const PILL_TONES: Record<PillTone, string> = {
  success: "bg-theme-success text-theme-pill-text",
  pending: "bg-theme-pending text-theme-on-accent",
  danger: "bg-theme-warning text-theme-pill-text",
  info: "bg-theme-info text-theme-pill-text",
  neutral: "bg-theme-neutral text-theme-pill-text",
};

/** A status pill: always words (never colour alone). */
export function Pill({ tone, children, className, ...rest }: React.HTMLAttributes<HTMLSpanElement> & { tone: PillTone }) {
  return (
    <span className={cn("inline-flex items-center rounded-full px-3 py-1 text-xs leading-none font-semibold whitespace-nowrap", PILL_TONES[tone], className)} {...rest}>
      {children}
    </span>
  );
}

/** A horizontal progress track (decorative: the numbers beside it carry the meaning). */
export function ProgressTrack({ value, total, height = 6, className }: { value: number; total: number; height?: 6 | 8; className?: string }) {
  return (
    <div aria-hidden className={cn("w-full overflow-hidden rounded-full bg-theme-surface-2", height === 8 ? "h-2" : "h-1.5", className)}>
      <div className="h-full rounded-full bg-theme-accent transition-[width] duration-300 motion-reduce:transition-none" style={{ width: `${percentOf(value, total)}%` }} />
    </div>
  );
}

/** Copy `value`, then say "Copied" for a moment (button label and a polite announcement). */
export function CopyButton({ value, label, className, testId }: { value: string; label?: string; className?: string; testId?: string }) {
  const { text } = useI18n();
  const [copied, setCopied] = React.useState(false);
  const timer = React.useRef<ReturnType<typeof setTimeout> | null>(null);
  React.useEffect(
    () => () => {
      if (timer.current) clearTimeout(timer.current);
    },
    [],
  );
  async function copy() {
    const method = await copyText(value);
    if (!method) {
      announce(text("Could not copy. Select the text and copy it by hand."), "assertive");
      return;
    }
    setCopied(true);
    announce(text("Copied"));
    if (timer.current) clearTimeout(timer.current);
    timer.current = setTimeout(() => setCopied(false), COPIED_MS);
  }
  const Icon = copied ? Check : Copy;
  return (
    <button
      type="button"
      onClick={copy}
      data-testid={testId}
      className={cn(
        "inline-flex min-h-11 shrink-0 items-center justify-center gap-1.5 rounded-[6px] border border-theme-text px-3.5 py-2.5 font-display text-[10px] tracking-[1px] text-theme-text uppercase transition-colors hover:bg-theme-accent-soft focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text",
        className,
      )}
    >
      <Icon aria-hidden className="size-3.5" />
      {copied ? text("Copied") : (label ?? text("Copy"))}
    </button>
  );
}

/** A read-only value box (link, code) with its copy button. */
export function CopyRow({ value, shown, strong, testId, label }: { value: string; shown?: string; strong?: boolean; testId?: string; label: string }) {
  return (
    <div className="flex items-stretch gap-2">
      <div
        className={cn(
          "flex min-h-11 min-w-0 flex-1 items-center rounded-[6px] border border-theme-border bg-theme-input-soft px-3 py-2.5",
          strong ? "text-base font-semibold tracking-[2px]" : "text-sm",
        )}
        data-testid={testId ? `${testId}-value` : undefined}
      >
        <span className="truncate" title={value}>
          {shown ?? value}
        </span>
      </div>
      <CopyButton value={value} testId={testId} className="" label={label} />
    </div>
  );
}

export const INPUT_CLASS =
  "min-h-12 w-full rounded-[6px] border border-theme-border bg-theme-input-soft px-3 py-2.5 text-base text-theme-text outline-none placeholder:text-theme-text-faint focus-visible:border-theme-accent focus-visible:ring-2 focus-visible:ring-theme-accent/40 aria-invalid:border-theme-warning aria-invalid:ring-2 aria-invalid:ring-theme-warning/30 disabled:opacity-60";

/** Props a form control gets from its field (a render prop, so any control can be used). */
export type FieldControlProps = {
  id: string;
  "aria-invalid": boolean;
  "aria-describedby": string | undefined;
};

/**
 * Keep a focused text control in view when the phone keyboard opens: put it on a form (`onFocusCapture`) and the
 * focused input or textarea is scrolled to the middle of the visible area once the keyboard has resized the viewport.
 * Selects open their own native picker and are left alone.
 */
export function scrollFocusedIntoView(event: React.FocusEvent<HTMLElement>) {
  const target = event.target;
  if (!(target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement)) return;
  window.setTimeout(() => target.scrollIntoView?.({ block: "center", behavior: "smooth" }), 250);
}

/**
 * One labelled field: label, control, hint and the error under it, linked with `aria-describedby` / `aria-invalid`.
 * Messages are rendered as given (yup messages are translated, API messages arrive localized).
 */
export function PortalField({
  label,
  error,
  hint,
  className,
  children,
}: {
  label: React.ReactNode;
  error?: string;
  hint?: React.ReactNode;
  className?: string;
  children: (props: FieldControlProps) => React.ReactNode;
}) {
  const id = React.useId();
  const hintId = `${id}-hint`;
  const errorId = `${id}-error`;
  const describedBy = [hint ? hintId : null, error ? errorId : null].filter(Boolean).join(" ") || undefined;
  return (
    <div className={cn("grid gap-1.5", className)} data-invalid={error ? true : undefined}>
      <label htmlFor={id} className="text-sm font-medium text-theme-text">
        {label}
      </label>
      {children({ id, "aria-invalid": Boolean(error), "aria-describedby": describedBy })}
      {hint ? (
        <p id={hintId} className="text-xs text-theme-text-muted italic">
          {hint}
        </p>
      ) : null}
      <p id={errorId} role={error ? "alert" : undefined} className={cn("text-[13px] text-theme-danger-text", !error && "sr-only")}>
        {error}
      </p>
    </div>
  );
}

/** A notice strip: warning (red) or info (gold). */
export function Notice({
  tone,
  title,
  children,
  className,
  ...rest
}: React.HTMLAttributes<HTMLDivElement> & {
  tone: "warning" | "info" | "success";
  title?: string;
}) {
  return (
    <div
      {...rest}
      className={cn(
        "grid gap-1.5 rounded-[6px] border px-4 py-3.5",
        tone === "warning" && "border-theme-warning bg-theme-warning/35",
        tone === "info" && "border-theme-accent bg-theme-accent-soft",
        tone === "success" && "border-theme-success bg-theme-success/15",
        className,
      )}
    >
      {title ? <p className="text-sm leading-snug font-semibold text-theme-text">{title}</p> : null}
      {children}
    </div>
  );
}

/** Skeleton line/box for loading states. */
export function Shimmer({ className }: { className?: string }) {
  return <div aria-hidden className={cn("animate-pulse rounded-[6px] bg-theme-surface-2 motion-reduce:animate-none", className)} />;
}

/** A pill-shaped choice (platform, filter, time slot): a real button with `aria-pressed` (or `aria-checked` when it is a radio). */
export function ChoicePill({
  selected,
  onClick,
  children,
  className,
  disabled,
  ...rest
}: Omit<React.ButtonHTMLAttributes<HTMLButtonElement>, "onClick"> & { selected: boolean; onClick: () => void }) {
  return (
    <button
      type="button"
      {...(rest.role === "radio" ? { "aria-checked": selected } : { "aria-pressed": selected })}
      disabled={disabled}
      onClick={onClick}
      className={cn(
        "inline-flex min-h-11 items-center justify-center rounded-full border px-4 py-2 text-sm transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text disabled:opacity-50",
        selected ? "border-theme-accent bg-theme-surface font-semibold text-theme-text" : "border-transparent bg-theme-surface-2 text-theme-text-muted hover:border-theme-border",
        className,
      )}
      {...rest}
    >
      {children}
    </button>
  );
}

/** A round advisor avatar: the photo from the API, else the initial on gold. */
export function PartnerAvatar({ name, image, className }: { name: string; image?: string; className?: string }) {
  const [failed, setFailed] = React.useState(false);
  const show = image && !failed;
  return (
    <span aria-hidden className={cn("flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-full bg-theme-accent font-display text-base text-theme-on-accent-soft", className)}>
      {show ? (
        // eslint-disable-next-line @next/next/no-img-element
        <img src={image} alt="" className="size-full object-cover" loading="lazy" onError={() => setFailed(true)} />
      ) : (
        name.charAt(0).toUpperCase()
      )}
    </span>
  );
}
