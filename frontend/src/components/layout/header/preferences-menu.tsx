"use client";

import * as React from "react";
import { Check, ChevronDown, Globe, Monitor, Moon, Sun, type LucideIcon } from "lucide-react";

import { FEATURES } from "@/config/features";
import { localeLabels } from "@/i18n/config";
import { useI18n } from "@/i18n/i18n-provider";
import { APPEARANCES, type Appearance } from "@/lib/appearance";
import { cn } from "@/lib/utils";
import { useLocaleSwitch } from "@/components/layout/use-locale-switch";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";

const FOCUS = "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text";
const LABEL = "font-display text-[10px] tracking-[2px] text-theme-text-muted";

const APPEARANCE_ICONS: Record<Appearance, LucideIcon> = { light: Sun, dark: Moon, system: Monitor };
const APPEARANCE_LABELS: Record<Appearance, string> = { light: "light", dark: "dark", system: "system" };

export type AppearanceControl = { pending?: boolean; value: Appearance; onChange: (next: Appearance) => void };

/** The language choices: a list in the preferences panel, a compact "EN FR ES" row in the phone menu. */
export function LanguageOptions({ variant, onChosen }: { variant: "list" | "row"; onChosen?: () => void }) {
  const { locale, locales, switchTo } = useLocaleSwitch();
  const { t } = useI18n();
  const choose = (next: (typeof locales)[number]) => {
    switchTo(next);
    onChosen?.();
  };
  if (variant === "row") {
    return (
      <div role="group" aria-label={t("nav.changeLanguage")} className="flex items-center justify-center gap-6 text-sm">
        {locales.map((option) => (
          <button
            key={option}
            type="button"
            lang={option}
            aria-label={localeLabels[option].name}
            aria-current={option === locale ? "true" : undefined}
            onClick={() => choose(option)}
            className={cn("rounded-sm px-1 py-2", FOCUS, option === locale ? "font-medium text-theme-text underline underline-offset-4" : "text-theme-text-muted")}
          >
            {localeLabels[option].short}
          </button>
        ))}
      </div>
    );
  }
  return (
    <ul role="group" aria-label={t("nav.changeLanguage")} className="flex flex-col gap-0.5">
      {locales.map((option) => {
        const current = option === locale;
        return (
          <li key={option}>
            <button
              type="button"
              lang={option}
              aria-current={current ? "true" : undefined}
              onClick={() => choose(option)}
              className={cn(
                "flex w-full items-center justify-between rounded-[7px] px-2.5 py-2 text-left text-sm",
                FOCUS,
                current ? "bg-theme-surface-2 font-medium text-theme-text" : "text-theme-text-muted hover:bg-theme-surface-2/60",
              )}
            >
              {localeLabels[option].name}
              {current ? <Check aria-hidden size={14} /> : null}
            </button>
          </li>
        );
      })}
    </ul>
  );
}

export function AppearanceSwitch({ control }: { control: AppearanceControl }) {
  const { text } = useI18n();
  return (
    <div role="radiogroup" aria-label={text("Appearance")} className="flex gap-1 overflow-hidden rounded-[10px] bg-theme-surface-2 p-1">
      {APPEARANCES.map((option) => {
        const Icon = APPEARANCE_ICONS[option];
        const selected = control.value === option;
        return (
          <button
            key={option}
            type="button"
            role="radio"
            aria-checked={selected}
            disabled={control.pending}
            onClick={() => control.onChange(option)}
            className={cn(
              "flex min-w-0 flex-1 items-center justify-center gap-1.5 min-h-11 flex-wrap rounded-[7px] border px-1 py-[7px] text-[13px] text-theme-text",
              FOCUS,
              selected ? "border-theme-accent bg-theme-surface" : "border-transparent",
            )}
          >
            <Icon aria-hidden size={14} />
            {text(APPEARANCE_LABELS[option])}
          </button>
        );
      })}
    </div>
  );
}

/**
 * The preferences pill of the header (language, and the appearance when the
 * theme toggle is enabled) with its panel (Figma 1405:6138 and 1660:13183).
 * The appearance switch renders only when `FEATURES.themeToggle` is on and an
 * appearance control is given.
 */
export function PreferencesMenu({ appearance, className }: { appearance?: AppearanceControl; className?: string }) {
  const { text, t } = useI18n();
  const { locale } = useLocaleSwitch();
  const [open, setOpen] = React.useState(false);
  const showAppearance = FEATURES.themeToggle && appearance !== undefined;
  const CurrentIcon = appearance ? APPEARANCE_ICONS[appearance.value] : Sun;
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <button
          type="button"
          // The name starts with the visible text (WCAG 2.5.3, label in name).
          aria-label={`${localeLabels[locale].short}, ${t("nav.changeLanguage")}`}
          data-testid="preferences-trigger"
          className={cn("flex items-center gap-1.5 rounded-full bg-theme-pref-pill px-2 py-1.5 text-theme-text", FOCUS, className)}
        >
          <Globe aria-hidden size={14} />
          <span className="text-sm font-medium tracking-[0.5px]">{localeLabels[locale].short}</span>
          {showAppearance ? (
            <>
              <span aria-hidden className="text-sm text-theme-text-faint">·</span>
              <CurrentIcon aria-hidden size={15} />
            </>
          ) : null}
          <ChevronDown aria-hidden size={12} />
        </button>
      </PopoverTrigger>
      <PopoverContent align="end" className="flex w-[min(330px,calc(100vw-2rem))] flex-col gap-3 rounded-[12px] border border-theme-border bg-theme-surface p-4 shadow-[0_10px_14px_rgba(33,26,13,0.18)]" aria-label={text("Preferences")}>
        {showAppearance && appearance ? (
          <>
            <p className={LABEL}>{text("APPEARANCE")}</p>
            <AppearanceSwitch control={appearance} />
            <div className="h-px w-full bg-theme-border" aria-hidden />
          </>
        ) : null}
        <p className={LABEL}>{text("LANGUAGE")}</p>
        <LanguageOptions variant="list" onChosen={() => setOpen(false)} />
      </PopoverContent>
    </Popover>
  );
}
