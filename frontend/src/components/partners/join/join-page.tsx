"use client";

import * as React from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";

import { COMPANY } from "@/config/company";
import { useI18n } from "@/i18n/i18n-provider";
import { creatorsApi, type CreatorInvitePreview } from "@/lib/api/creators";
import { errorMessage, toApiError } from "@/lib/api/errors";
import { useSession } from "@/lib/auth/session-provider";
import { formatMoneyWhole } from "@/lib/creators/format";
import { legalPath } from "@/lib/creators/legal-links";
import { joinReturnPath, partnersPath } from "@/lib/creators/routes";
import { signupUrl } from "@/lib/navigation";
import { useAsync } from "@/lib/use-async";
import { cn } from "@/lib/utils";
import { PublicFrame } from "@/components/layout/public-frame";
import { ErrorState } from "@/components/feedback/error-state";
import { Button } from "@/components/ui/button";
import { FoundingBadge, termsSentence } from "@/components/partners/dashboard/welcome-card";
import { Kicker, Notice, PortalCard, Shimmer } from "@/components/partners/ui";

/** The invitation token of the address (`?token=`); null when there is none or it is malformed. */
export function inviteTokenFromParams(params: Pick<URLSearchParams, "get">): string | null {
  const token = params.get("token")?.trim() ?? "";
  return /^[A-Za-z0-9_-]{16,256}$/.test(token) ? token : null;
}

function TermsSummary({ invite }: { invite: CreatorInvitePreview }) {
  const { text, locale } = useI18n();
  const { terms } = invite;
  const bonuses = new Intl.ListFormat(locale, { style: "long", type: "conjunction" }).format(terms.milestones_cents.map((cents) => formatMoneyWhole(cents, locale)));
  return (
    <ul className="m-0 grid list-disc gap-1.5 pl-5 text-[15px] leading-[1.5] text-theme-text marker:text-theme-accent" data-testid="invite-terms">
      <li>{termsSentence(terms, text)}</li>
      <li>{text("{value0} free reading minutes, one time, with our partner readers.", { value0: terms.credit_minutes })}</li>
      <li>{text("cash bonuses at {value0} in sales.", { value0: bonuses })}</li>
      <li>{text("commissions are approved {value0} days after each payment, then paid out once a month.", { value0: terms.approval_delay_days })}</li>
    </ul>
  );
}

/** Accept checkbox, terms and the agreement link: the signed-in step. */
function AcceptStep({ invite, token }: { invite: CreatorInvitePreview; token: string }) {
  const { text, locale } = useI18n();
  const router = useRouter();
  const { updateUser } = useSession();
  const [agreed, setAgreed] = React.useState(false);
  const [busy, setBusy] = React.useState(false);
  const [error, setError] = React.useState<string | null>(null);
  const id = React.useId();

  async function accept(event: React.FormEvent) {
    event.preventDefault();
    if (!agreed || busy) return;
    setBusy(true);
    setError(null);
    try {
      const dashboard = await creatorsApi.accept({ token, agreement_version: invite.agreement_version });
      // The header and menus offer the portal from now on.
      updateUser((user) => ({ ...user, creator: { status: dashboard.creator.status, founding: dashboard.creator.founding } }));
      router.replace(partnersPath(locale));
    } catch (err) {
      setError(text(errorMessage(toApiError(err))));
      setBusy(false);
    }
  }

  return (
    <form onSubmit={accept} className="grid gap-4" noValidate data-testid="invite-accept-form">
      <TermsSummary invite={invite} />
      <p className="text-[13px] text-theme-text-muted">
        {text("The binding text is the Creator Program Agreement.")}{" "}
        <Link href={legalPath(locale, "creator-agreement")} target="_blank" className="font-medium text-theme-accent-strong underline underline-offset-2">
          {text("Read the agreement")}
        </Link>
      </p>
      <div className="flex items-start gap-3">
        <input
          id={id}
          type="checkbox"
          checked={agreed}
          onChange={(event) => setAgreed(event.target.checked)}
          className="mt-1 size-5 shrink-0 accent-[var(--sy-theme-accent-strong)]"
          data-testid="invite-agree"
        />
        <label htmlFor={id} className="text-[15px] leading-snug text-theme-text">
          {text("I have read and accept the Creator Program Agreement (version {value0}).", { value0: invite.agreement_version })}
        </label>
      </div>
      {error ? (
        <p role="alert" className="text-[13px] text-theme-danger-text" data-testid="invite-error">
          {error}
        </p>
      ) : null}
      <Button type="submit" variant="primary" size="l" disabled={!agreed || busy} className="w-full" data-testid="invite-accept">
        {busy ? text("Joining…") : text("Accept and join")}
      </Button>
    </form>
  );
}

/** What to say for an invitation that cannot be accepted. */
/** API errors of the invitation lookup that are a problem with the link itself (anything else offers a retry). */
const INVITE_ERRORS: Partial<Record<string, InviteProblemKind>> = { invite_expired: "expired", invalid_token: "unknown", not_found: "unknown" };

/** Why an invitation cannot be accepted: an API status, or `unknown` for a link the API does not know (replaced or withdrawn). */
type InviteProblemKind = Exclude<CreatorInvitePreview["status"], "valid" | "sign_in_required"> | "unknown";

function InviteProblem({ status }: { status: InviteProblemKind }) {
  const { text, locale } = useI18n();
  const copy = {
    expired: { title: "This invitation has expired", body: "Invitations are valid for a limited time. Write to us and we will send a new one." },
    unknown: { title: "This invitation link is no longer valid", body: "A newer invitation may have replaced it, or it was withdrawn. Write to us and we will send a new one." },
    used: { title: "This invitation was already used", body: "If it was you, sign in to open your partner portal." },
    email_mismatch: { title: "This invitation is for another email address", body: "Sign in with the email address the invitation was sent to, or write to us to change it." },
  }[status];
  return (
    <Notice tone="warning" role="alert" title={text(copy.title)} data-testid={`invite-${status}`}>
      <p className="text-[13px] text-theme-text-muted">{text(copy.body)}</p>
      <div className="mt-1 flex flex-wrap gap-3">
        {status === "used" ? (
          <Button asChild variant="primary" size="m">
            <Link href={partnersPath(locale)}>{text("Open the partner portal")}</Link>
          </Button>
        ) : null}
        <Button asChild variant="outlined" size="m">
          <a href={`mailto:${COMPANY.partnersEmail}`}>{text("Write to us")}</a>
        </Button>
      </div>
    </Notice>
  );
}

/**
 * `/partners/join?token=…`: where the invitation e-mail leads. Signed out: who invited you, the terms, and "sign in"
 * or "create account", both coming back here with the token. Signed in: the terms summary, the agreement link and the
 * accept checkbox; accepting joins the program and opens the portal.
 */
export function JoinPage() {
  // The router's query, not `window.location`: after signing in, the page renders before the address bar changes.
  // A prerender has no query, so the card renders on the client (the boundary shows the loading card meanwhile).
  return (
    <PublicFrame>
      <div className="mx-auto grid w-full max-w-xl gap-5 px-5 py-10 lg:py-16">
        <React.Suspense fallback={<JoinCardFrame body={<InviteLoading />} />}>
          <JoinCard />
        </React.Suspense>
      </div>
    </PublicFrame>
  );
}

function JoinCard() {
  const { status, user } = useSession();
  const { text, locale } = useI18n();
  const token = inviteTokenFromParams(useSearchParams());
  const signedOut = status === "anonymous";
  const invite = useAsync((signal) => creatorsApi.invite(token ?? "", signal), [token, user?.id ?? "anon"], Boolean(token) && status !== "loading");
  const data = invite.data;
  const next = token ? joinReturnPath(locale, token) : null;

  let body: React.ReactNode;
  if (!token) {
    body = (
      <Notice tone="warning" role="alert" title={text("This invitation link is incomplete")} data-testid="invite-missing">
        <p className="text-[13px] text-theme-text-muted">{text("Open the link from your invitation email again, or write to {value0} for a new one.", { value0: COMPANY.partnersEmail })}</p>
      </Notice>
    );
  } else if (invite.error && !data) {
    const problem = INVITE_ERRORS[toApiError(invite.error).code];
    body = problem ? <InviteProblem status={problem} /> : <ErrorState error={invite.error} onRetry={invite.reload} />;
  } else if (!data || status === "loading") {
    body = <InviteLoading />;
  } else if (data.status === "expired" || data.status === "used" || data.status === "email_mismatch") {
    body = <InviteProblem status={data.status} />;
  } else if (signedOut || data.status === "sign_in_required") {
    body = (
      <div className="grid gap-4" data-testid="invite-signed-out">
        <TermsSummary invite={data} />
        <p className="text-[13px] text-theme-text-muted">
          {data.email_hint ? text("This invitation was sent to {value0}. Sign in or create an account with that address to accept it.", { value0: data.email_hint }) : text("Sign in or create an account with the address the invitation was sent to.")}
        </p>
        <div className="grid gap-3 sm:grid-cols-2">
          <Button asChild variant="primary" size="l">
            <Link href={signupUrl(locale, next)} data-testid="invite-signup">
              {text("Create account")}
            </Link>
          </Button>
          <Button asChild variant="outlined" size="l">
            <Link href={`/${locale}/login?next=${encodeURIComponent(next ?? "")}`} data-testid="invite-login">
              {text("Sign in")}
            </Link>
          </Button>
        </div>
      </div>
    );
  } else {
    body = <AcceptStep invite={data} token={token} />;
  }

  return <JoinCardFrame invite={data} body={body} />;
}

/** The invitation card: the greeting (by name once the invitation is known) above the step. */
function JoinCardFrame({ invite, body }: { invite?: CreatorInvitePreview | null; body: React.ReactNode }) {
  const { text } = useI18n();
  return (
    <PortalCard className={cn("grid gap-4 p-6")} data-testid="join-card">
      <Kicker>{text("partner program")}</Kicker>
      {invite?.founding ? <FoundingBadge /> : null}
      <h1 className="text-[28px] leading-tight text-theme-text">
        {invite?.display_name ? text("welcome, {value0}", { value0: invite.display_name }) : text("join the Staryield partner program")}
      </h1>
      {body}
    </PortalCard>
  );
}

function InviteLoading() {
  const { text } = useI18n();
  return (
    <div role="status" aria-busy="true" className="grid gap-3">
      <p className="sr-only">{text("Loading your invitation…")}</p>
      <Shimmer className="h-6 w-2/3" />
      <Shimmer className="h-24" />
    </div>
  );
}

