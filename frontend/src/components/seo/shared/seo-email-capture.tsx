"use client";

import * as React from "react";
import { useId } from "react";
import { CheckCircle2 } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import { emailRule } from "@/lib/schemas/common";
import { cn } from "@/lib/utils";
import { SeoButton } from "@/components/seo/shared/seo-button";

type Status = { state: "idle" } | { state: "sending" } | { state: "done" } | { state: "error"; message: string };

/**
 * "SEO / Email capture" (Figma 1383:2941): a heading, an e-mail field and
 * "SUBSCRIBE". The address is validated here (the same rule as every form)
 * and handed to `onSubscribe`, which talks to whatever list the page uses and
 * rejects with a message-bearing Error when it fails (shown under the field,
 * with the form still filled so the visitor can retry). The field keeps its
 * valid/invalid state in `aria-invalid`.
 */
export function SeoEmailCapture({
  heading,
  onSubscribe,
  className,
}: {
  heading: string;
  /** Subscribes the address. Reject (throw) to show an error; `Error.message` is shown if it is a user-safe string. */
  onSubscribe: (email: string) => Promise<void>;
  className?: string;
}) {
  const { text } = useI18n();
  const id = useId();
  const [email, setEmail] = React.useState("");
  const [fieldError, setFieldError] = React.useState<string | null>(null);
  const [status, setStatus] = React.useState<Status>({ state: "idle" });
  const errorId = `${id}-error`;
  const rule = React.useMemo(() => emailRule(text), [text]);

  async function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (status.state === "sending") return;
    let valid: string;
    try {
      valid = await rule.validate(email);
    } catch (error) {
      setFieldError(error instanceof Error ? error.message : text("Enter a valid email address."));
      return;
    }
    setFieldError(null);
    setStatus({ state: "sending" });
    try {
      await onSubscribe(valid);
      setStatus({ state: "done" });
    } catch {
      setStatus({ state: "error", message: text("We could not subscribe you right now. Please try again.") });
    }
  }

  if (status.state === "done") {
    return (
      <section className={cn("flex flex-col items-center gap-3.5 rounded-[3px] bg-theme-surface p-8 text-center", className)} aria-live="polite" data-testid="email-capture-done">
        <CheckCircle2 aria-hidden className="size-6 text-theme-success" />
        <p className="text-xl text-theme-text">{text("You are subscribed. Check your inbox soon.")}</p>
      </section>
    );
  }

  const message = fieldError ?? (status.state === "error" ? status.message : null);
  return (
    <section aria-labelledby={`${id}-title`} className={cn("flex flex-col items-center gap-3.5 rounded-[3px] bg-theme-surface p-8", className)}>
      <h2 id={`${id}-title`} className="text-center text-2xl font-normal text-theme-text">
        {heading}
      </h2>
      <form noValidate onSubmit={(event) => void submit(event)} className="flex w-full flex-wrap items-start justify-center gap-2.5">
        <div className="flex min-w-0 flex-1 basis-[240px] flex-col gap-1 sm:max-w-[280px]">
          <label htmlFor={`${id}-email`} className="sr-only">
            {text("Your email")}
          </label>
          <input
            id={`${id}-email`}
            type="email"
            inputMode="email"
            autoComplete="email"
            enterKeyHint="send"
            placeholder={text("your email")}
            value={email}
            onChange={(event) => {
              setEmail(event.target.value);
              if (fieldError) setFieldError(null);
            }}
            // Keep the field above the phone keyboard.
            onFocus={(event) => event.currentTarget.scrollIntoView({ block: "center", behavior: "smooth" })}
            aria-invalid={message ? true : undefined}
            aria-describedby={message ? errorId : undefined}
            className="h-10 w-full rounded-[3px] border border-theme-border bg-theme-surface px-4 text-[15px] font-light text-theme-text placeholder:text-theme-text-faint focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text aria-invalid:border-theme-warning"
          />
          {message ? (
            <p id={errorId} role="alert" className="text-sm text-theme-danger-text">
              {message}
            </p>
          ) : null}
        </div>
        <SeoButton type="submit" disabled={status.state === "sending"} aria-busy={status.state === "sending"}>
          {text("SUBSCRIBE")}
        </SeoButton>
      </form>
    </section>
  );
}
