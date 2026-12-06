"use client";

import { creatorsApi } from "@/lib/api/creators";
import { useCreatorUpdates } from "@/lib/creators/portal-provider";
import { useAsync } from "@/lib/use-async";

/** The partner readers, bookable days and minutes left (`GET /me/creator/booking-options`), refetched when a booking changes. */
export function useBookingOptions(enabled = true) {
  const state = useAsync((signal) => creatorsApi.bookingOptions(signal), [], enabled);
  useCreatorUpdates(["booking"], state.reload);
  return state;
}
