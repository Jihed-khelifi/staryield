"use client";

import * as React from "react";
import { ChevronDown } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import { CREATOR_CODE_MAX, normalizeCreatorCode } from "@/lib/creators/creator-code";
import { cn } from "@/lib/utils";

/** The problem with what was typed, as copy: nothing for an empty field (the code is optional). */
export function creatorCodeProblem(value: string): string | null {
  if (!value.trim()) return null;
  return normalizeCreatorCode(value) ? null : "A creator code has 3 to 32 letters, digits, dashes or underscores.";
}

/**
 * "Have a creator code?": collapsed until opened (or prefilled), then a labelled field with its message under it.
 * Shared by the sign-up form (the code rides along with the account) and the credit-pack checkout (a button applies it
 * to an existing account, passed as `action`). The caller owns the value and the server message; format problems are
 * shown here as soon as the field was left.
 */
export function CreatorCodeDisclosure({
  value,
  onChange,
  serverError,
  forceError,
  defaultOpen = false,
  action,
  disabled,
  testId = "creator-code",
}: {
  value: string;
  onChange: (value: string) => void;
  /** A message from the API, already translated, under the field. */
  serverError?: string | null;
  /** Show the format problem now (a submit with an invalid code). */
  forceError?: boolean;
  defaultOpen?: boolean;
  /** Rendered after the field (the checkout's "Apply"). */
  action?: React.ReactNode;
  disabled?: boolean;
  testId?: string;
}) {
  const { text } = useI18n();
  const id = React.useId();
  const [open, setOpen] = React.useState(defaultOpen);
  const [touched, setTouched] = React.useState(false);
  // A code that arrives after mounting (a `?code=` link kept it) opens the disclosure.
  const shown = open || Boolean(value);
  const problem = creatorCodeProblem(value);
  const message = serverError ?? (problem && (touched || forceError) ? text(problem) : null);
  return (
    <div className="grid gap-2" data-testid={testId}>
      <button
        type="button"
        aria-expanded={shown}
        aria-controls={`${id}-panel`}
        onClick={() => setOpen(!shown)}
        className="inline-flex min-h-11 items-center gap-1.5 self-start text-sm font-medium underline underline-offset-2 focus-visible:outline-2 focus-visible:outline-offset-2"
        data-testid={`${testId}-toggle`}
      >
        {text("Have a creator code?")}
        <ChevronDown aria-hidden className={cn("size-4 transition-transform", shown && "rotate-180")} />
      </button>
      <div id={`${id}-panel`} hidden={!shown} className="grid gap-1.5">
        <label htmlFor={id} className="auth-label">
          {text("Creator code")} <span className="opacity-70">({text("optional")})</span>
        </label>
        <div className="flex items-start gap-2">
          <input
            id={id}
            type="text"
            value={value}
            disabled={disabled}
            onChange={(event) => onChange(event.target.value.toUpperCase().replace(/\s+/g, "").slice(0, CREATOR_CODE_MAX))}
            onBlur={() => setTouched(true)}
            autoComplete="off"
            autoCapitalize="characters"
            spellCheck={false}
            enterKeyHint="done"
            maxLength={CREATOR_CODE_MAX}
            aria-invalid={Boolean(message)}
            aria-describedby={`${id}-message`}
            className="auth-input min-w-0 flex-1 tracking-[1.5px] uppercase"
            data-testid={`${testId}-input`}
          />
          {action}
        </div>
        <p id={`${id}-message`} role={message ? "alert" : undefined} className="field-message" data-tone={message ? "error" : undefined} data-testid={`${testId}-message`}>
          {message ?? text("Codes from our partner creators add free minutes to your account.")}
        </p>
      </div>
    </div>
  );
}
