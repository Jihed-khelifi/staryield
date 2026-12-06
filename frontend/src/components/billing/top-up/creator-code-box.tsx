"use client";

import * as React from "react";
import { CheckCircle2 } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import { creatorsApi } from "@/lib/api/creators";
import { errorMessage, toApiError } from "@/lib/api/errors";
import { normalizeCreatorCode } from "@/lib/creators/creator-code";
import { useSession } from "@/lib/auth/session-provider";
import { announce } from "@/components/feedback/live-region";
import { CreatorCodeDisclosure, creatorCodeProblem } from "@/components/creators/creator-code-field";
import { Button } from "@/components/ui/button";

/**
 * "Have a creator code?" in the credit-pack checkout, for clients who have not bought credits yet (the API refuses it
 * after a first purchase, to an account already bound and for a creator's own code). Applying binds the account to the
 * creator and adds the audience's bonus minutes; the wallet is refreshed. Unknown and not-eligible codes are shown
 * under the field, so the person can change the code or just carry on and pay.
 */
export function CreatorCodeBox() {
  const { text } = useI18n();
  const { reload } = useSession();
  const [value, setValue] = React.useState("");
  const [error, setError] = React.useState<string | null>(null);
  const [busy, setBusy] = React.useState(false);
  const [bonus, setBonus] = React.useState<number | null>(null);
  const [checked, setChecked] = React.useState(false);

  async function apply() {
    setChecked(true);
    const code = normalizeCreatorCode(value);
    if (!code) return;
    setBusy(true);
    setError(null);
    try {
      const result = await creatorsApi.bindCode(code);
      setBonus(result.bonus_minutes);
      announce(text("Creator code added: {value0} free minutes.", { value0: result.bonus_minutes }));
      // The bonus minutes are in the wallet now.
      void reload();
    } catch (err) {
      setError(text(errorMessage(toApiError(err))));
    } finally {
      setBusy(false);
    }
  }

  if (bonus !== null)
    return (
      <p role="status" className="top-up-notice" data-testid="creator-code-success">
        <CheckCircle2 aria-hidden size={18} className="shrink-0" />
        {bonus > 0 ? text("Creator code added: {value0} free minutes.", { value0: bonus }) : text("Creator code added.")}
      </p>
    );
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        void apply();
      }}
      className="mb-4"
      data-testid="checkout-creator-code"
    >
      <CreatorCodeDisclosure
        value={value}
        onChange={(next) => {
          setValue(next);
          setError(null);
        }}
        serverError={error}
        forceError={checked}
        disabled={busy}
        testId="checkout-creator-code-field"
        action={
          <Button type="submit" variant="outlined" size="m" disabled={busy || !value.trim() || creatorCodeProblem(value) !== null} data-testid="creator-code-apply">
            {busy ? text("Adding…") : text("Apply")}
          </Button>
        }
      />
    </form>
  );
}
