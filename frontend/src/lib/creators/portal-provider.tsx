"use client";

/**
 * The creator portal's state, one owner per piece:
 *  - server state: the dashboard (`GET /me/creator?range=`), one request per range change, shared by every page of the
 *    portal (the header's payout pill, the tax banner and the dashboard blocks all read it); a refresh keeps the last
 *    good copy on screen;
 *  - client state: the selected range.
 * The realtime event `creator.updated {reason}` refetches the dashboard (every reason changes something it shows),
 * coalesced to one request per burst; pages with their own data subscribe to the reasons that concern them with
 * `useCreatorUpdates`.
 */
import * as React from "react";

import type { ApiError } from "@/lib/api/errors";
import { creatorsApi, DEFAULT_RANGE, type CreatorDashboard, type CreatorRange, type CreatorUpdateReason, type CreatorUpdatedEvent } from "@/lib/api/creators";
import { useRealtimeEvent } from "@/lib/auth/session-provider";
import { useAsync } from "@/lib/use-async";

/** A burst of events is read with one refetch. */
export const PORTAL_REFRESH_DEBOUNCE_MS = 400;

export type PortalContextValue = {
  dashboard: CreatorDashboard | null;
  error: ApiError | null;
  loading: boolean;
  reload: () => void;
  range: CreatorRange;
  setRange: (range: CreatorRange) => void;
  /** Update the cached dashboard from a write's answer (tax form saved, bank details saved). */
  patch: (update: (current: CreatorDashboard) => CreatorDashboard) => void;
};

const PortalContext = React.createContext<PortalContextValue | null>(null);

export function CreatorPortalProvider({ children, initialRange = DEFAULT_RANGE }: { children: React.ReactNode; initialRange?: CreatorRange }) {
  const [range, setRange] = React.useState<CreatorRange>(initialRange);
  const state = useAsync((signal) => creatorsApi.dashboard(range, signal), [range]);
  const { reload, setData } = state;

  const timer = React.useRef<ReturnType<typeof setTimeout> | null>(null);
  React.useEffect(
    () => () => {
      if (timer.current) clearTimeout(timer.current);
    },
    [],
  );
  useRealtimeEvent<CreatorUpdatedEvent>("creator.updated", () => {
    if (timer.current) return;
    timer.current = setTimeout(() => {
      timer.current = null;
      reload();
    }, PORTAL_REFRESH_DEBOUNCE_MS);
  });

  const patch = React.useCallback(
    (update: (current: CreatorDashboard) => CreatorDashboard) => setData((current) => (current ? update(current) : current)),
    [setData],
  );

  const value = React.useMemo<PortalContextValue>(
    () => ({ dashboard: state.data, error: state.error, loading: state.loading, reload, range, setRange, patch }),
    [state.data, state.error, state.loading, reload, range, patch],
  );
  return <PortalContext.Provider value={value}>{children}</PortalContext.Provider>;
}

export function useCreatorPortal(): PortalContextValue {
  const ctx = React.useContext(PortalContext);
  if (!ctx) throw new Error("useCreatorPortal must be used inside <CreatorPortalProvider>");
  return ctx;
}

/** The dashboard, for components that only render once it is loaded (the shell guarantees it). */
export function useCreatorDashboard(): CreatorDashboard {
  const { dashboard } = useCreatorPortal();
  if (!dashboard) throw new Error("useCreatorDashboard needs a loaded dashboard");
  return dashboard;
}

/** Run `onChange` when the API says one of `reasons` changed (the page refetches its own data). */
export function useCreatorUpdates(reasons: readonly CreatorUpdateReason[], onChange: () => void) {
  useRealtimeEvent<CreatorUpdatedEvent>("creator.updated", (event) => {
    if (reasons.includes(event.reason)) onChange();
  });
}
