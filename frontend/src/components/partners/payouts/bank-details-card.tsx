"use client";

import * as React from "react";
import { Landmark } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import { creatorsApi, type PayoutAccountView } from "@/lib/api/creators";
import { regionName } from "@/lib/format";
import { bankKindFor, currenciesFor, defaultCurrencyFor, PAYOUT_COUNTRIES } from "@/lib/creators/payout-currencies";
import { groupIban } from "@/lib/creators/bank";
import { useCreatorPortal } from "@/lib/creators/portal-provider";
import { applyApiError } from "@/lib/forms/server-errors";
import { useSchemaForm } from "@/lib/forms/use-schema-form";
import { emptyPayoutAccountForm, payoutAccountSchema, regionRequired, toPayoutInput, type PayoutAccountFormValues } from "@/lib/schemas/payout-account";
import { useAsync } from "@/lib/use-async";
import { isPasswordNotSet, PasswordNotSetNotice } from "@/components/account/settings/password-not-set";
import { announce } from "@/components/feedback/live-region";
import { ErrorState } from "@/components/feedback/error-state";
import { Form, FormRootError } from "@/components/ui/form";
import { Button } from "@/components/ui/button";
import { CardTitle, INPUT_CLASS, Pill, PortalCard, PortalField, scrollFocusedIntoView, Shimmer } from "@/components/partners/ui";

function currencyName(code: string, locale: string): string {
  try {
    return new Intl.DisplayNames([locale], { type: "currency" }).of(code) ?? code;
  } catch {
    return code;
  }
}

const SELECT_CLASS = `${INPUT_CLASS} appearance-none bg-[url('data:image/svg+xml;utf8,<svg xmlns=%22http://www.w3.org/2000/svg%22 width=%2212%22 height=%228%22 viewBox=%220 0 12 8%22><path d=%22M1 1l5 5 5-5%22 fill=%22none%22 stroke=%22%235d5241%22 stroke-width=%221.5%22/></svg>')] bg-[length:12px_8px] bg-[right_14px_center] bg-no-repeat pr-9`;

/** The saved account as the portal shows it: only the country, currency, holder and the last four characters. */
function SavedAccount({ account, onEdit }: { account: PayoutAccountView; onEdit: () => void }) {
  const { text, locale } = useI18n();
  return (
    <div className="grid gap-3" data-testid="bank-saved">
      <dl className="m-0 grid gap-2.5 text-sm">
        <div className="grid gap-0.5">
          <dt className="text-xs text-theme-text-faint">{text("country of your bank")}</dt>
          <dd className="m-0 text-theme-text">{regionName(account.country, locale) || account.country}</dd>
        </div>
        <div className="grid gap-0.5">
          <dt className="text-xs text-theme-text-faint">{text("currency")}</dt>
          <dd className="m-0 text-theme-text">
            {account.currency} · {currencyName(account.currency, locale)}
          </dd>
        </div>
        <div className="grid gap-0.5">
          <dt className="text-xs text-theme-text-faint">{text("account holder")}</dt>
          <dd className="m-0 text-theme-text">{account.account_holder}</dd>
        </div>
        <div className="grid gap-0.5">
          <dt className="text-xs text-theme-text-faint">{account.method === "ach" ? text("account number") : text("IBAN or account number")}</dt>
          <dd className="m-0 font-medium tracking-wide text-theme-text" data-testid="bank-hint">
            •••• •••• {account.hint}
          </dd>
        </div>
      </dl>
      <p className="text-xs text-theme-text-faint italic">{text("only the last 4 characters are shown after saving.")}</p>
      <Button type="button" variant="outlined" size="s" className="justify-self-start" onClick={onEdit} data-testid="bank-edit">
        {text("Edit bank details")}
      </Button>
    </div>
  );
}

function BankForm({ onSaved, onCancel, initialCountry }: { onSaved: (account: PayoutAccountView) => void; onCancel?: () => void; initialCountry: string }) {
  const { text, locale } = useI18n();
  const form = useSchemaForm(payoutAccountSchema, { defaultValues: emptyPayoutAccountForm(initialCountry) satisfies PayoutAccountFormValues });
  const { errors } = form.formState;
  const country = form.watch("country");
  const addressCountry = form.watch("address.country");
  const kind = country ? bankKindFor(country) : null;
  const countries = React.useMemo(
    () => [...PAYOUT_COUNTRIES].map((code) => ({ code, name: regionName(code, locale) || code })).sort((a, b) => a.name.localeCompare(b.name, locale)),
    [locale],
  );
  const countryField = form.register("country", {
    onChange: (event: React.ChangeEvent<HTMLSelectElement>) => {
      const next = event.target.value;
      form.setValue("currency", next === "US" ? "USD" : defaultCurrencyFor(next), { shouldValidate: form.formState.isSubmitted });
      if (!form.getValues("address.country")) form.setValue("address.country", next);
    },
  });

  const [noPassword, setNoPassword] = React.useState(false);

  async function submit(values: PayoutAccountFormValues) {
    setNoPassword(false);
    try {
      const saved = await creatorsApi.savePayoutAccount(toPayoutInput(values));
      form.reset(emptyPayoutAccountForm(saved.country));
      announce(text("Bank details saved."));
      onSaved(saved);
    } catch (err) {
      form.resetField("password"); // a wrong or missing password is never kept in the form
      if (isPasswordNotSet(err)) {
        setNoPassword(true);
        return;
      }
      applyApiError(form, err, { text });
    }
  }

  const err = (message?: string) => message;
  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(submit)} onFocusCapture={scrollFocusedIntoView} noValidate className="grid gap-3.5" data-testid="bank-form">
        <PortalField label={text("country of your bank")} error={err(errors.country?.message)}>
          {(props) => (
            <select {...props} {...countryField} className={SELECT_CLASS} data-testid="bank-country">
              <option value="">{text("Choose a country")}</option>
              {countries.map((c) => (
                <option key={c.code} value={c.code}>
                  {c.name}
                </option>
              ))}
            </select>
          )}
        </PortalField>
        {kind ? (
          <>
            <PortalField
              label={text("currency")}
              error={err(errors.currency?.message)}
              hint={country === "US" ? text("US accounts are paid in USD by free ACH transfer.") : text("we never send USD abroad, so your bank can't take fees out of it.")}
            >
              {(props) => (
                <select {...props} {...form.register("currency")} className={SELECT_CLASS} disabled={country === "US"} data-testid="bank-currency">
                  {currenciesFor(country).map((code) => (
                    <option key={code} value={code}>
                      {code} · {currencyName(code, locale)}
                    </option>
                  ))}
                </select>
              )}
            </PortalField>
            <PortalField label={text("account holder")} error={err(errors.account_holder?.message)}>
              {(props) => <input {...props} {...form.register("account_holder")} type="text" autoComplete="name" className={INPUT_CLASS} data-testid="bank-holder" />}
            </PortalField>

            {kind === "ach" ? (
              <>
                <PortalField label={text("routing number (ABA)")} error={err(errors.routing_number?.message)}>
                  {(props) => <input {...props} {...form.register("routing_number")} type="text" inputMode="numeric" autoComplete="off" maxLength={11} className={INPUT_CLASS} data-testid="bank-routing" />}
                </PortalField>
                <PortalField label={text("account number")} error={err(errors.account_number?.message)}>
                  {(props) => <input {...props} {...form.register("account_number")} type="text" inputMode="numeric" autoComplete="off" maxLength={20} className={INPUT_CLASS} data-testid="bank-account" />}
                </PortalField>
                <PortalField label={text("account type")} error={err(errors.account_type?.message)}>
                  {(props) => (
                    <select {...props} {...form.register("account_type")} className={SELECT_CLASS} data-testid="bank-type">
                      <option value="checking">{text("checking")}</option>
                      <option value="savings">{text("savings")}</option>
                    </select>
                  )}
                </PortalField>
              </>
            ) : null}
            {kind === "iban" ? (
              <>
                <PortalField label={text("IBAN")} error={err(errors.iban?.message)} hint={text("only the last 4 characters are shown after saving.")}>
                  {(props) => (
                    <input
                      {...props}
                      {...form.register("iban", { onBlur: (event: React.FocusEvent<HTMLInputElement>) => form.setValue("iban", groupIban(event.target.value)) })}
                      type="text"
                      autoComplete="off"
                      autoCapitalize="characters"
                      spellCheck={false}
                      className={INPUT_CLASS}
                      data-testid="bank-iban"
                    />
                  )}
                </PortalField>
                <PortalField label={`${text("SWIFT/BIC")} (${text("optional")})`} error={err(errors.swift_bic?.message)}>
                  {(props) => <input {...props} {...form.register("swift_bic")} type="text" autoComplete="off" autoCapitalize="characters" spellCheck={false} className={INPUT_CLASS} data-testid="bank-swift" />}
                </PortalField>
              </>
            ) : null}
            {kind === "wire" ? (
              <>
                <PortalField label={text("account number")} error={err(errors.account_number?.message)}>
                  {(props) => <input {...props} {...form.register("account_number")} type="text" autoComplete="off" autoCapitalize="characters" spellCheck={false} className={INPUT_CLASS} data-testid="bank-account" />}
                </PortalField>
                <PortalField label={text("SWIFT/BIC")} error={err(errors.swift_bic?.message)}>
                  {(props) => <input {...props} {...form.register("swift_bic")} type="text" autoComplete="off" autoCapitalize="characters" spellCheck={false} className={INPUT_CLASS} data-testid="bank-swift" />}
                </PortalField>
                <PortalField label={text("bank name")} error={err(errors.bank_name?.message)}>
                  {(props) => <input {...props} {...form.register("bank_name")} type="text" autoComplete="off" className={INPUT_CLASS} data-testid="bank-name" />}
                </PortalField>
                <PortalField label={`${text("bank address")} (${text("optional")})`} error={err(errors.bank_address?.message)}>
                  {(props) => <input {...props} {...form.register("bank_address")} type="text" autoComplete="off" className={INPUT_CLASS} />}
                </PortalField>
              </>
            ) : null}

            <fieldset className="grid gap-3.5">
              <legend className="mb-1 text-sm font-semibold text-theme-text">{text("your address")}</legend>
              <PortalField label={text("street address")} error={err(errors.address?.line1?.message)}>
                {(props) => <input {...props} {...form.register("address.line1")} type="text" autoComplete="address-line1" className={INPUT_CLASS} data-testid="address-line1" />}
              </PortalField>
              <PortalField label={`${text("apartment, suite")} (${text("optional")})`} error={err(errors.address?.line2?.message)}>
                {(props) => <input {...props} {...form.register("address.line2")} type="text" autoComplete="address-line2" className={INPUT_CLASS} />}
              </PortalField>
              <div className="grid gap-3.5 sm:grid-cols-2">
                <PortalField label={text("city")} error={err(errors.address?.city?.message)}>
                  {(props) => <input {...props} {...form.register("address.city")} type="text" autoComplete="address-level2" className={INPUT_CLASS} data-testid="address-city" />}
                </PortalField>
                <PortalField
                  label={regionRequired(addressCountry) ? text("state or region") : `${text("state or region")} (${text("optional")})`}
                  error={err(errors.address?.region?.message)}
                >
                  {(props) => <input {...props} {...form.register("address.region")} type="text" autoComplete="address-level1" className={INPUT_CLASS} data-testid="address-region" />}
                </PortalField>
                <PortalField label={text("postal code")} error={err(errors.address?.postal_code?.message)}>
                  {(props) => <input {...props} {...form.register("address.postal_code")} type="text" autoComplete="postal-code" className={INPUT_CLASS} data-testid="address-postal" />}
                </PortalField>
                <PortalField label={text("country of your address")} error={err(errors.address?.country?.message)}>
                  {(props) => (
                    <select {...props} {...form.register("address.country")} autoComplete="country" className={SELECT_CLASS}>
                      <option value="">{text("Choose a country")}</option>
                      {countries.map((c) => (
                        <option key={c.code} value={c.code}>
                          {c.name}
                        </option>
                      ))}
                    </select>
                  )}
                </PortalField>
              </div>
            </fieldset>
          </>
        ) : null}
        {kind ? (
          <>
            <PortalField label={text("Current password")} error={err(errors.password?.message)} hint={text("We ask for it every time bank details change.")}>
              {(props) => <input {...props} {...form.register("password")} type="password" autoComplete="current-password" className={INPUT_CLASS} data-testid="bank-password" />}
            </PortalField>
            {noPassword ? <PasswordNotSetNotice /> : null}
          </>
        ) : null}
        <FormRootError />
        <div className="flex flex-wrap items-center gap-3 pb-1">
          <Button type="submit" variant="primary" size="m" disabled={form.formState.isSubmitting || !kind} data-testid="bank-save">
            {form.formState.isSubmitting ? text("Saving…") : text("Save bank details")}
          </Button>
          {onCancel ? (
            <Button type="button" variant="text" size="m" onClick={onCancel}>
              {text("Cancel")}
            </Button>
          ) : null}
        </div>
      </form>
    </Form>
  );
}

/** "2. bank details" (Figma 1484:12282): the form for the country's kind of account, then a masked view with "update". */
export function BankDetailsCard() {
  const { text } = useI18n();
  const { patch, reload } = useCreatorPortal();
  const account = useAsync((signal) => creatorsApi.payoutAccount(signal), []);
  const [editing, setEditing] = React.useState(false);
  const { data, setData } = account;
  const loaded = !account.loading || data !== null || account.error !== null;
  const saved = data;

  function onSaved(next: PayoutAccountView) {
    setData(next);
    setEditing(false);
    patch((current) => ({ ...current, payout_account_saved: true }));
    // Saving may release a hold on the next payout.
    reload();
  }

  return (
    <PortalCard className="grid content-start gap-3" aria-labelledby="bank-title" data-testid="bank-card">
      <div className="flex items-center justify-between gap-3">
        <CardTitle id="bank-title" className="text-2xl">
          2. {text("bank details")}
        </CardTitle>
        {saved ? <Pill tone="success">{text("saved")}</Pill> : loaded && !account.error ? <Pill tone="danger">{text("missing")}</Pill> : null}
      </div>
      {account.error && !data ? (
        <ErrorState error={account.error} onRetry={account.reload} compact title={text("Your bank details could not be loaded.")} />
      ) : !loaded ? (
        <div role="status" aria-busy="true" className="grid gap-2">
          <p className="sr-only">{text("Loading your bank details…")}</p>
          <Shimmer className="h-11" />
          <Shimmer className="h-11" />
        </div>
      ) : saved && !editing ? (
        <SavedAccount account={saved} onEdit={() => setEditing(true)} />
      ) : (
        <>
          <p className="flex items-start gap-2 text-xs text-theme-text-faint italic">
            <Landmark aria-hidden className="mt-0.5 size-3.5 shrink-0" />
            {text("in the US we ask for your account and routing number; elsewhere, an IBAN or account number and the SWIFT/BIC code of your bank.")}
          </p>
          <BankForm key={saved ? "edit" : "new"} initialCountry={saved?.country ?? ""} onSaved={onSaved} onCancel={saved ? () => setEditing(false) : undefined} />
        </>
      )}
    </PortalCard>
  );
}
