"use client";

import * as React from "react";
import { useToast } from "@/components/feedback/toast-provider";
import { meApi } from "@/lib/api/endpoints";
import { useAppearance } from "@/lib/appearance";
import { useSession } from "@/lib/auth/session-provider";
import { applyTheme, currentTheme, themeFromCookieHeader, themeSlug, type ThemeLabel } from "@/lib/theme";

type ThemeWriter = { pending: boolean; save: (theme: ThemeLabel) => Promise<boolean> };
const Writer = React.createContext<ThemeWriter>({ pending: false, save: async (theme) => { applyTheme(theme); return true; } });

export function useAppearanceControl() {
  const { appearance } = useAppearance();
  const { pending, save } = React.useContext(Writer);
  return { value: appearance, onChange: save, pending };
}

/** Guests keep the cookie. Signed-in changes are applied only after the API accepts them. */
export function ThemeSync({ children }: { children: React.ReactNode }) {
  const { user, updateUser, status } = useSession();
  const toast = useToast();
  const saved = user?.profile.theme;
  const [pending, setPending] = React.useState(false);
  React.useEffect(() => {
    if (!saved) return;
    const theme = themeSlug(saved);
    if (theme !== currentTheme() || theme !== themeFromCookieHeader(document.cookie)) applyTheme(theme);
  }, [saved, user?.id]);

  const writer = React.useMemo(() => ({
    pending: pending || status === "loading",
    async save(theme: ThemeLabel) {
      if (pending || status === "loading") return false;
      if (!user) {
        applyTheme(theme);
        return true;
      }
      if (theme === currentTheme()) return true;
      setPending(true);
      try {
        const saved = await meApi.update({ theme });
        updateUser((current) => current.id === saved.id
          ? { ...current, profile: { ...current.profile, theme: saved.profile.theme } }
          : current);
        return true;
      } catch (error) {
        toast.showError(error);
        return false;
      } finally {
        setPending(false);
      }
    },
  }), [pending, status, toast, updateUser, user]);

  return <Writer.Provider value={writer}>{children}</Writer.Provider>;
}
