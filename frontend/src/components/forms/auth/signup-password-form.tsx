"use client";

import * as React from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import posthog from "posthog-js";

import { useI18n } from "@/i18n/i18n-provider";
import { track } from "@/lib/analytics";
import { attributionForSignup } from "@/lib/attribution";
import { forgetReferral } from "@/lib/referral"; // growth: referrals
import { authApi } from "@/lib/api/endpoints";
import { errorMessage, toApiError } from "@/lib/api/errors";
import { useSession } from "@/lib/auth/session-provider";
import { useSafeNext } from "@/lib/auth/use-safe-next";
import { keepNext, signupUrl, withNext } from "@/lib/navigation";
import { applyApiError } from "@/lib/forms/server-errors";
import { useSchemaForm } from "@/lib/forms/use-schema-form";
import { newPasswordSchema, type NewPasswordValues } from "@/lib/schemas/auth";
import { useToast } from "@/components/feedback/toast-provider";
import { Form, FormRootError } from "@/components/ui/form";
import { ReferralWelcome } from "@/components/referrals/referral-welcome"; // growth: referrals
import { CreatorCodeDisclosure, creatorCodeProblem } from "@/components/creators/creator-code-field"; // creator program
import { CREATOR_CODE_KEPT_EVENT, forgetCreatorCode, keepCreatorCode, loadCreatorCode } from "@/lib/creators/creator-code";

import { AuthCard, AuthShell, clearSignupEmail, readSignupEmail } from "./auth-card";
import { NewPasswordFields } from "./new-password-fields";

/** Step 2 of sign-up: choose a password, then the account is created. */
type QuizSignup = { email:string; name:string; birth:string; onBack:()=>void; invalid:()=>void; };
export function SignupPasswordForm({ quiz }: {quiz?: QuizSignup}={}) {
  const { text, locale } = useI18n();
  const router = useRouter();
  const { setUser } = useSession();
  const toast = useToast();
  // The way back to step 1 or to the sign-in keeps where the person was heading.
  const next = useSafeNext(locale);
  const form = useSchemaForm(newPasswordSchema, { defaultValues: { password: "", confirm: "" } });
  // The email belongs to step 1, so its problems get a way back there.
  const [emailProblem, setEmailProblem] = React.useState<"taken" | "invalid" | null>(null);
  // Creator program: "Have a creator code?" (prefilled from a `?code=` link kept in this browser).
  const [creatorCode, setCreatorCode] = React.useState("");
  const [creatorCodeError, setCreatorCodeError] = React.useState<string | null>(null);
  const [creatorCodeChecked, setCreatorCodeChecked] = React.useState(false);

  React.useEffect(() => {
    const load = () => setCreatorCode((current) => current || (loadCreatorCode() ?? ""));
    load();
    window.addEventListener(CREATOR_CODE_KEPT_EVENT, load);
    return () => window.removeEventListener(CREATOR_CODE_KEPT_EVENT, load);
  }, []);

  const changeCreatorCode = (value: string) => {
    setCreatorCode(value);
    setCreatorCodeError(null);
    // The attribution sent with the sign-up (and with Google) reads the kept code: keep what is typed, forget the rest.
    keepCreatorCode(value || null);
  };

  const inQuiz=!!quiz;
  React.useEffect(() => {
    track("signup_step_viewed", { step: "password" });
    if (!inQuiz && !readSignupEmail()) router.replace(keepNext(`/${locale}/signup`, window.location.search, locale));
  }, [locale, router, inQuiz]);

  async function submit(values: NewPasswordValues) {
    setEmailProblem(null);
    setCreatorCodeChecked(true);
    if (creatorCodeProblem(creatorCode)) {
      quiz?.invalid();
      // The format is wrong: say so under the field, nothing is sent.
      document.getElementById("signup-creator-code")?.querySelector("input")?.focus();
      return;
    }
    const input = { email: quiz?.email ?? readSignupEmail(), ...(quiz && {display_name:quiz.name,birth_date:quiz.birth}), password: values.password, accept_terms: true, locale };
    if (!input.email) {
      router.replace(keepNext(`/${locale}/signup`, window.location.search, locale));
      return;
    }
    // First-touch campaign attribution (UTM / short link), when any.
    const attribution = attributionForSignup();
    try {
      let res;
      try {
        res = await authApi.register({ ...input, attribution });
      } catch (err) {
        // Attribution is best effort: never let it block a sign-up.
        const e = toApiError(err);
        // A creator code the API refuses is the person's to fix: it is never dropped silently.
        if (e.code === "validation_failed" && e.fields["attribution.creator_code"]) throw err;
        if (!attribution || e.code !== "validation_failed" || !Object.keys(e.fields).some((f) => f.startsWith("attribution"))) throw err;
        res = await authApi.register(input);
      }
      setUser(res.user);
      posthog.capture("user_signed_up", { method: "password", source: quiz ? "quiz" : "signup_form" });
      clearSignupEmail();
      // Growth: the welcome e-mail carries the confirmation link (non-blocking: the next step continues).
      // Only when the account says a link is waiting (none goes to an address that refuses e-mail).
      if (res.user.email_verified === false && res.user.email_verification) toast.show({ tone: "info", message: text("We sent a confirmation link to {value0}. Open it to confirm your email.", { value0: input.email }), durationMs: 9000 });
      forgetReferral(); // the invite was used by this account
      forgetCreatorCode(); // creator program: so was the code
      track("signup_step_completed", { step: "password" });
      // The birth step ends sign-up and honours `?next=` (the chat the visitor came to book).
      if (!quiz) router.push(keepNext(`/${locale}/signup/birth`, window.location.search, locale));
    } catch (err) {
      const e = toApiError(err);
      if (e.code === "creator_code_unknown" || (e.code === "validation_failed" && e.fields["attribution.creator_code"])) {
        setCreatorCodeError(text(e.code === "creator_code_unknown" ? errorMessage(e) : e.fields["attribution.creator_code"]));
        document.getElementById("signup-creator-code")?.querySelector("input")?.focus();
      } else if (e.code === "validation_failed" && e.fields.email) {
        form.setError("root.server", { type: "server", message: e.fields.email });
        setEmailProblem("invalid");
      } else {
        applyApiError(form, err, { text });
        if (e.code === "email_taken") setEmailProblem("taken");
      }
      quiz?.invalid();
      track("error_displayed", { code: String(e.code), step: "password" });
    }
  }

  const fields = (
      <Form {...form}>
        <AuthCard
          title="Create password"
          onSubmit={form.handleSubmit(submit, quiz?.invalid)}
          pending={form.formState.isSubmitting}
          testId="signup-password-form"
        >
          <FormRootError className="mt-4">
            {emailProblem === "taken" ? (
              <Link className="font-semibold underline" href={withNext(`/${locale}/login`, next)}>
                {text("Log In")}
              </Link>
            ) : emailProblem === "invalid" && !quiz ? (
              <Link className="font-semibold underline" href={signupUrl(locale, next)}>
                {text("Change email")}
              </Link>
            ) : null}
          </FormRootError>
          <NewPasswordFields control={form.control} />
          <div id="signup-creator-code" className="mt-5">
            <CreatorCodeDisclosure value={creatorCode} onChange={changeCreatorCode} serverError={creatorCodeError} forceError={creatorCodeChecked} testId="signup-creator-code" />
          </div>
        </AuthCard>
      </Form>
  );
  if (quiz) return <>{fields}<button type="button" className="mt-4 underline" onClick={quiz.onBack} disabled={form.formState.isSubmitting}>{text("Change email")}</button></>;
  return <AuthShell><ReferralWelcome placement="signup" />{fields}</AuthShell>;
}
