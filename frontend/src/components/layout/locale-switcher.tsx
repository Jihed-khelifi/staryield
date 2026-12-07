"use client";

import { FiCheck, FiChevronDown, FiGlobe } from "react-icons/fi";

import { localeLabels } from "@/i18n/config";
import { useI18n } from "@/i18n/i18n-provider";
import { cn } from "@/lib/utils";
import { useLocaleSwitch } from "@/components/layout/use-locale-switch";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

export function LocaleSwitcher({ className }: { className?: string }) {
  const { t } = useI18n();
  const { locale, locales, switchTo } = useLocaleSwitch();

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          variant="ghost"
          size="sm"
          // The name starts with the visible text (WCAG 2.5.3, label in name).
          aria-label={`${localeLabels[locale].short}, ${t("nav.changeLanguage")}`}
          className={cn(
            "gap-1.5 font-serif text-ink hover:bg-gold/15",
            className,
          )}
        >
          <FiGlobe aria-hidden />
          <span>{localeLabels[locale].short}</span>
          <FiChevronDown aria-hidden className="opacity-60" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent
        align="end"
        className="min-w-40 rounded-xl border-gold/40 bg-cream-light p-1.5 font-serif text-ink shadow-lg"
      >
        {locales.map((option) => (
          <DropdownMenuItem
            key={option}
            onSelect={() => switchTo(option)}
            className="justify-between rounded-lg focus:bg-gold/15 focus:text-ink"
            lang={option}
          >
            <span>{localeLabels[option].name}</span>
            {option === locale ? (
              <FiCheck aria-hidden className="text-amber" />
            ) : null}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
