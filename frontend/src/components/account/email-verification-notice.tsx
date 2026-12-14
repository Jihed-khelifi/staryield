"use client";

import * as React from "react";
import { MailCheck } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import { useSession } from "@/lib/auth/session-provider";
import { ResendVerification } from "@/components/account/resend-verification";

/**
 * Account overview card for an address that is not verified yet: why it
 * matters and the send / resend control. It says a link was sent only when
 * one is waiting (`email_verification` on the account): accounts created
 * before verification existed, or by the team, never received one. It
 * disappears as soon as the address is verified, in this tab or any other
 * (the realtime event updates the session).
 */
export function EmailVerificationNotice() {
  const { text } = useI18n();
  const { status, user } = useSession();
  if (status !== "authenticated" || !user || user.email_verified !== false) return null;
  return (
    <section
      className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-theme-border bg-theme-surface-2 px-4 py-2"
      aria-labelledby="verify-email-title"
      data-testid="email-verification-notice"
    >
      <div className="flex items-start gap-3">
        <MailCheck aria-hidden className="size-5 shrink-0 text-theme-accent-strong" strokeWidth={1.6} />
        <div className="flex flex-col gap-1">
          <h2 id="verify-email-title" className="text-sm font-medium text-theme-text">
            {text("Confirm your email address")}
          </h2>
          <p className="sr-only" data-testid="email-verification-notice-body">
            {user.email_verification
              ? text("We sent a link to {value0}. Confirming it secures your account and lets us send you reading receipts and account notices.", { value0: user.email })
              : text("Confirming {value0} secures your account and lets us send you reading receipts and account notices. We'll email you a link.", { value0: user.email })}
          </p>
        </div>
      </div>
      <ResendVerification />
    </section>
  );
}
