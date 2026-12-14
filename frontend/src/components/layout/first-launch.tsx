"use client";

import { useEffect, useRef, useState } from "react";
import { Check } from "lucide-react";
import { SunLogo } from "@/components/brand/sun-logo";
import { Button } from "@/components/ui/button";
import { localeLabels } from "@/i18n/config";
import { useI18n } from "@/i18n/i18n-provider";
import { isStandalone } from "@/lib/push";
import { THEMES, type ThemeLabel } from "@/lib/theme";
import { useSession } from "@/lib/auth/session-provider";
import { useAppearanceControl } from "./theme-sync";
import { useLocaleSwitch } from "./use-locale-switch";
import "./first-launch.css";

const completed = "sy.app.preferences.v1";

// An install is shared by all roles. Never interrupt a web campaign or deep link to a chat.
export function FirstLaunch() {
  const [open, setOpen] = useState(false);
  const { status } = useSession();
  useEffect(() => {
    if (!isStandalone() || !/^\/[^/]+\/?$/.test(location.pathname)) return;
    try {
      if (localStorage.getItem(completed)) return;
    } catch {
      // A storage-restricted browser can still use the regular preferences menu.
      return;
    }
    const frame = requestAnimationFrame(() => setOpen(true));
    return () => cancelAnimationFrame(frame);
  }, []);
  return open && status !== "loading" ? <Preferences close={() => setOpen(false)} /> : null;
}

function Preferences({ close }: { close: () => void }) {
  const { text, t } = useI18n();
  const { locale, locales, switchTo } = useLocaleSwitch();
  const { user } = useSession();
  const appearance = useAppearanceControl();
  // The locale proxy already resolves the device language and any earlier preference.
  const [language, setLanguage] = useState(locale);
  const [failed, setFailed] = useState(false);
  const [theme, setTheme] = useState<ThemeLabel>(user ? appearance.value : "system");
  const dialog = useRef<HTMLDialogElement>(null);
  const [title, accent] = text("make it feel *yours*").split("*");
  useEffect(() => {
    const el = dialog.current;
    el?.showModal();
    return () => el?.close();
  }, []);

  async function save() {
    setFailed(false);
    if (!(await appearance.onChange(theme))) {
      setFailed(true);
      return;
    }
    try {
      localStorage.setItem(completed, "1");
    } catch {
      // A failed device write should never lock the reader out of the app.
    }
    close();
    switchTo(language);
  }

  return (
    <dialog ref={dialog} className="app-welcome" aria-labelledby="launch-title" onCancel={close}>
      <div>
        <header className="text-center">
          <SunLogo large />
          <p className="mt-2 font-display uppercase text-lg tracking-[0.23em]">{t("nav.brand")}</p>
          <h1 id="launch-title" className="my-2 text-[28px] leading-tight">{title}<em className="text-theme-accent">{accent}</em></h1>
          <p className="text-theme-text-muted">{text("Pick a language and a look. You can change both later in settings.")}</p>
        </header>
        <fieldset disabled={appearance.pending}>
          <legend>{text("Language")}</legend>
          <div className="grid grid-cols-2 gap-2">
            {locales.map((code) => (
              <label key={code} lang={code} className="flex items-center justify-between px-3 py-2">
                <input type="radio" className="sr-only" name="locale" checked={language === code} onChange={() => setLanguage(code)} />
                <span>{localeLabels[code].name}<small aria-hidden className="block font-display uppercase text-xs">{localeLabels[code].short}</small></span>
                {language === code && <Check size={16} aria-hidden />}
              </label>
            ))}
          </div>
        </fieldset>
        <fieldset disabled={appearance.pending}>
          <legend>{text("Appearance")}</legend>
          <div className="grid grid-cols-3 gap-2">
            {THEMES.map((option) => (
              <label key={option} className="block p-1.5 text-center">
                <input type="radio" className="sr-only" name="appearance" checked={theme === option} onChange={() => setTheme(option)} />
                <span aria-hidden className="look-preview" data-look={option} />
                {text(option === "system" ? "auto" : option)}
              </label>
            ))}
          </div>
        </fieldset>
        {failed && <p role="alert">{text("Could not save your appearance. Try again.")}</p>}
        <Button className="mt-auto w-full" variant="primary" size="l" disabled={appearance.pending} onClick={save}>{text("Continue")}</Button>
      </div>
    </dialog>
  );
}
