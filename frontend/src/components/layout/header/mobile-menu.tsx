"use client";

import * as React from "react";
import Link from "next/link";
import { ChevronDown, Menu } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import { cn } from "@/lib/utils";
import type { HeaderNavEntry } from "@/components/layout/header/header-chrome";
import { useAppearanceControl } from "@/components/layout/theme-sync";
import { AppearanceSwitch, LanguageOptions } from "@/components/layout/header/preferences-menu";
import { ToolsMenuPanel } from "@/components/layout/header/tools-menu";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from "@/components/ui/sheet";

const ROW = "flex w-full items-center justify-between border-b border-theme-border py-4 text-left text-[20px] text-theme-text";
const FOCUS = "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text";

/**
 * The phone menu (Figma "State / Mobile / Menu open" 1423:14169): the same
 * navigation entries as the desktop bar (the tools open in place), then the
 * `account` block the header passes (sign up / log in, or the account links)
 * and the language row. The sheet scrolls and stays inside the dynamic
 * viewport, so browser chrome never hides its end.
 */
export function HeaderMobileMenu({
  entries,
  account,
  className,
}: {
  entries: readonly HeaderNavEntry[];
  /** Rendered after the navigation; receives a callback that closes the menu. */
  account: (close: () => void) => React.ReactNode;
  className?: string;
}) {
  const control = useAppearanceControl();
  const { text, t } = useI18n();
  const [open, setOpen] = React.useState(false);
  const [toolsOpen, setToolsOpen] = React.useState(false);
  const close = React.useCallback(() => setOpen(false), []);
  return (
    <Sheet open={open} onOpenChange={setOpen}>
      <SheetTrigger asChild>
        <Button variant="ghost" size="icon" aria-label={t("nav.openMenu")} className={cn("lg:hidden", className)} data-testid="mobile-menu-trigger">
          <Menu />
        </Button>
      </SheetTrigger>
      <SheetContent className="max-h-dvh overflow-y-auto bg-theme-bg pb-[env(safe-area-inset-bottom)] text-theme-text">
        <SheetHeader>
          <SheetTitle>{text("Staryield")}</SheetTitle>
        </SheetHeader>
        <nav aria-label={t("nav.menuTitle")} className="flex flex-col px-5">
          {entries.map((entry) =>
            entry.type === "tools" ? (
              <div key="tools">
                <button
                  type="button"
                  className={cn(ROW, FOCUS)}
                  aria-expanded={toolsOpen}
                  aria-controls="mobile-tools"
                  onClick={() => setToolsOpen((value) => !value)}
                >
                  {text("Tools")}
                  <ChevronDown aria-hidden size={16} className={cn("transition-transform motion-reduce:transition-none", toolsOpen && "rotate-180")} />
                </button>
                <div id="mobile-tools" hidden={!toolsOpen} className="py-3">
                  <ToolsMenuPanel layout="stacked" onNavigate={close} />
                </div>
              </div>
            ) : (
              <Link key={entry.id} href={entry.href} onClick={close} aria-current={entry.active ? "page" : undefined} className={cn(ROW, FOCUS, entry.active && "font-semibold")}>
                {entry.label}
              </Link>
            ),
          )}
        </nav>
        <div className="flex flex-col gap-4 px-5 pt-2 pb-6">
          {account(close)}
          <AppearanceSwitch control={control} />
          <LanguageOptions variant="row" onChosen={close} />
        </div>
      </SheetContent>
    </Sheet>
  );
}
