"use client";

import { FiGift } from "react-icons/fi";

import { useI18n } from "@/i18n/i18n-provider";
import type { ChatSession } from "@/lib/api/types";
import { cn } from "@/lib/utils";

/** Advisor side, creator program: this client is a partner creator (ClientProfile.partner_creator). */
export function PartnerBadge({ className }: { className?: string }) {
  const { text } = useI18n();
  return (
    <span
      className={cn("inline-flex w-fit items-center gap-1 rounded-full border border-gold/50 bg-cream-light px-2 py-0.5 font-ui text-xs font-medium text-ink", className)}
      data-testid="partner-badge"
    >
      <FiGift aria-hidden className="size-3" />
      {text("Partner creator")}
    </span>
  );
}

/**
 * Advisor side: a booked partner reading is paid with the partner's minutes (ChatSession.partner), so the advisor
 * sees how many are left. Renders nothing for ordinary readings.
 */
export function PartnerMinutesBanner({ partner }: { partner: ChatSession["partner"] | undefined }) {
  const { text } = useI18n();
  if (!partner) return null;
  return (
    <p
      role="status"
      className="mx-3 mt-2 flex items-center gap-2 rounded-lg border border-gold/40 bg-cream-light px-3 py-2 font-ui text-sm text-ink"
      data-testid="partner-minutes-banner"
    >
      <FiGift aria-hidden className="size-4 shrink-0" />
      <span>
        {text("Partner reading: {value0} of {value1} minutes left.", { value0: partner.minutes_left, value1: partner.minutes_total })}
      </span>
    </p>
  );
}
