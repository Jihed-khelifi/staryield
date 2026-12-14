"use client";
import { useState } from "react";
import Link from "next/link";
import { useI18n } from "@/i18n/i18n-provider";
import { applyApiError } from "@/lib/forms/server-errors";
import { useSchemaForm } from "@/lib/forms/use-schema-form";
import { signupEmailSchema } from "@/lib/schemas/auth";
import { FieldRow } from "@/components/ui/field";
import { Form, FormRootError } from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { ReferralWelcome } from "@/components/referrals/referral-welcome";
import { TermsField } from "@/components/forms/auth/terms-field";
import { GoogleButton } from "@/components/forms/auth/google-button";
import { SignupPasswordForm } from "@/components/forms/auth/signup-password-form";
import { track } from "@/lib/analytics";

export function QuizSignup({
  name,
  birth,
  minutes,
  save,
  invalid,
}: {
  name: string;
  birth: string;
  minutes: number;
  save: () => boolean;
  invalid: () => void;
}) {
  const { text, locale } = useI18n();
  const form = useSchemaForm(signupEmailSchema, { defaultValues: { email: "", terms: false } });
  const [email, setEmail] = useState("");
  if (email) return <SignupPasswordForm quiz={{ name, birth, email, invalid, onBack: () => setEmail("") }} />;
  return (
    <>
      <h1>
        {minutes ? text("save your reading and claim your {count} free minutes", { count: minutes }) : text("save your reading")}
      </h1>
      <ReferralWelcome placement="signup" />
      <Form {...form}>
        <form
          className="quiz-form"
          noValidate
          onSubmit={form.handleSubmit((values) => {
            track("signup_step_completed", { step: "email" });
            setEmail(values.email.trim());
          }, invalid)}
        >
          <FormRootError />
          <GoogleButton
            intent="signup"
            next={() => "/start"}
            beforeStart={async () => {
              if (!(await form.trigger("terms", { shouldFocus: true }))) {
                invalid();
                return false;
              }
              return save();
            }}
            onError={(e) => {
              applyApiError(form, e, { text });
              invalid();
            }}
          />
          <FieldRow control={form.control} name="email" label={text("Email Address")} className="mt-6">
            {(field) => (
              <Input
                {...field}
                className="auth-input"
                type="email"
                autoComplete="email"
                inputMode="email"
                maxLength={254}
                placeholder={text("example@email.com")}
              />
            )}
          </FieldRow>
          <TermsField control={form.control} />
          <p className="quiz-note">
            {text(
              "Email signup saves your name and birth date to your profile. Choose a password and add an optional code next.",
            )}
          </p>
          <Button variant="primary" type="submit" className="quiz-cta">
            {text("Continue")}
          </Button>
        </form>
      </Form>
      <Link
        href={`/${locale}/login?next=/${locale}/start`}
        onClick={(e) => {
          if (!save()) e.preventDefault();
        }}
        className="underline"
      >
        {text("Already have an account? Log in")}
      </Link>
    </>
  );
}
