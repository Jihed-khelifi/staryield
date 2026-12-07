/**
 * Bank details of a creator (docs/creator-program.md §5). One flat form for the three ways to enter an account
 * (US ACH, IBAN, other wire); the visible fields follow the country and each rule mirrors the API's, so what the form
 * accepts the API accepts, and the API's 422 `details.fields` land on the same names.
 */
import * as yup from "yup";

import type { TranslateCopy } from "@/i18n/translate-copy";
import {
  compact,
  ibanCountry,
  isValidAbaRouting,
  isValidIban,
  isValidSwift,
  isValidUsAccountNumber,
  isValidWireAccountNumber,
} from "@/lib/creators/bank";
import { bankKindFor, currenciesFor, PAYOUT_COUNTRIES, type BankKind } from "@/lib/creators/payout-currencies";
import type { PayoutAccountDetailsInput, PayoutAccountInput } from "@/lib/api/creators";

export const ADDRESS_LINE_MAX = 120;
export const HOLDER_MIN = 2;
export const HOLDER_MAX = 120;

export type PayoutAccountFormValues = {
  /** The current account password (re-checked by the API on every save); never stored beyond the form. */
  password: string;
  country: string;
  currency: string;
  account_holder: string;
  routing_number: string;
  account_number: string;
  account_type: "checking" | "savings";
  iban: string;
  swift_bic: string;
  bank_name: string;
  bank_address: string;
  address: { line1: string; line2: string; city: string; region: string; postal_code: string; country: string };
};

export const emptyPayoutAccountForm = (country = ""): PayoutAccountFormValues => ({
  password: "",
  country,
  currency: country === "US" ? "USD" : "",
  account_holder: "",
  routing_number: "",
  account_number: "",
  account_type: "checking",
  iban: "",
  swift_bic: "",
  bank_name: "",
  bank_address: "",
  address: { line1: "", line2: "", city: "", region: "", postal_code: "", country },
});

/** Only the fields of the bank kind are required; the others are ignored (and not sent). */
function onlyFor<T extends yup.Schema>(kinds: readonly BankKind[], build: (schema: T) => T) {
  return (schema: T, country: unknown): T => (kinds.includes(bankKindFor(String(country ?? ""))) ? build(schema) : schema);
}

export const payoutAccountSchema = (text: TranslateCopy) => {
  const line = (label: string) => yup.string().trim().max(ADDRESS_LINE_MAX, text("Use at most {value0} characters.", { value0: ADDRESS_LINE_MAX })).label(label);
  return yup.object({
    password: yup.string().required(text("Enter your current password.")),
    country: yup
      .string()
      .required(text("Choose the country of your bank."))
      .oneOf([...PAYOUT_COUNTRIES], text("Choose the country of your bank.")),
    currency: yup
      .string()
      .required(text("Choose a currency."))
      .when("country", ([country], schema) =>
        schema.test("currency", country === "US" ? text("Accounts in the US are paid in USD.") : text("We never send USD abroad: choose your bank's own currency."), (value) =>
          currenciesFor(String(country ?? "")).includes(String(value ?? "")),
        ),
      ),
    account_holder: yup
      .string()
      .trim()
      .required(text("Enter the name on the account."))
      .min(HOLDER_MIN, text("Enter the name on the account."))
      .max(HOLDER_MAX, text("Use at most {value0} characters.", { value0: HOLDER_MAX })),
    routing_number: yup.string().when("country", ([country], schema) =>
      onlyFor<yup.StringSchema>(["ach"], (s) =>
        s
          .required(text("Enter your 9-digit routing number."))
          .test("aba", text("This routing number does not look right: check the 9 digits."), (value) => isValidAbaRouting(value ?? "")),
      )(schema as yup.StringSchema, country),
    ),
    account_type: yup.string().oneOf(["checking", "savings"]).required(),
    account_number: yup.string().when("country", ([country], schema) =>
      onlyFor<yup.StringSchema>(["ach", "wire"], (s) =>
        String(country) === "US"
          ? s.required(text("Enter your account number.")).test("us-account", text("Account numbers have 4 to 17 digits."), (value) => isValidUsAccountNumber(value ?? ""))
          : s.required(text("Enter your account number.")).test("wire-account", text("This account number does not look right."), (value) => isValidWireAccountNumber(value ?? "")),
      )(schema as yup.StringSchema, country),
    ),
    iban: yup.string().when("country", ([country], schema) =>
      onlyFor<yup.StringSchema>(["iban"], (s) =>
        s
          .required(text("Enter your IBAN."))
          .test("iban", text("This IBAN does not look right: check its length and digits."), (value) => isValidIban(value ?? ""))
          .test("iban-country", text("This IBAN belongs to another country than your bank's."), (value) => !isValidIban(value ?? "") || ibanCountry(value ?? "") === country),
      )(schema as yup.StringSchema, country),
    ),
    swift_bic: yup.string().when("country", ([country], schema) => {
      const kind = bankKindFor(String(country ?? ""));
      const check = (s: yup.StringSchema) => s.test("swift", text("A SWIFT/BIC code has 8 or 11 letters and digits."), (value) => !value || isValidSwift(value));
      if (kind === "wire") return check((schema as yup.StringSchema).required(text("Enter the SWIFT/BIC code of your bank.")));
      return kind === "iban" ? check(schema as yup.StringSchema) : schema;
    }),
    bank_name: yup.string().when("country", ([country], schema) =>
      onlyFor<yup.StringSchema>(["wire"], (s) => s.trim().required(text("Enter the name of your bank.")).max(HOLDER_MAX, text("Use at most {value0} characters.", { value0: HOLDER_MAX })))(
        schema as yup.StringSchema,
        country,
      ),
    ),
    bank_address: line("bank address"),
    address: yup.object({
      line1: line("address").required(text("Enter your street address.")),
      line2: line("address 2"),
      city: yup.string().trim().required(text("Enter your city.")).max(ADDRESS_LINE_MAX, text("Use at most {value0} characters.", { value0: ADDRESS_LINE_MAX })),
      // A state is required for US addresses (the bank provider needs it), optional elsewhere: as the API.
      region: yup
        .string()
        .trim()
        .max(ADDRESS_LINE_MAX, text("Use at most {value0} characters.", { value0: ADDRESS_LINE_MAX }))
        .when("country", ([country], schema) =>
          regionRequired(String(country ?? ""))
            ? (schema as yup.StringSchema).required(text(REGION_MESSAGE)).min(2, text(REGION_MESSAGE))
            : schema,
        ),
      postal_code: yup.string().trim().required(text("Enter your postal code.")).max(32, text("Use at most {value0} characters.", { value0: 32 })),
      country: yup.string().required(text("Choose the country of your address.")),
    }),
  });
};

const REGION_MESSAGE = "Enter the state or region (up to 80 characters).";

/** Whether an address in this country needs its state (US addresses do: the bank provider requires it). */
export function regionRequired(addressCountry: string): boolean {
  return addressCountry === "US";
}

/** The body of PUT /me/creator/payout-account for the form's country (blank optional fields are left out). */
export function toPayoutInput(values: PayoutAccountFormValues): PayoutAccountInput {
  return { ...toAccountDetails(values), password: values.password };
}

function toAccountDetails(values: PayoutAccountFormValues): PayoutAccountDetailsInput {
  const address = {
    line1: values.address.line1.trim(),
    ...(values.address.line2.trim() ? { line2: values.address.line2.trim() } : {}),
    city: values.address.city.trim(),
    ...(values.address.region.trim() ? { region: values.address.region.trim() } : {}),
    postal_code: values.address.postal_code.trim(),
    country: values.address.country,
  };
  const account_holder = values.account_holder.trim();
  switch (bankKindFor(values.country)) {
    case "ach":
      return {
        country: "US",
        currency: "USD",
        account_holder,
        routing_number: values.routing_number.replace(/\s+/g, ""),
        account_number: values.account_number.replace(/\s+/g, ""),
        account_type: values.account_type,
        address,
      };
    case "iban":
      return {
        country: values.country,
        currency: values.currency,
        account_holder,
        iban: compact(values.iban),
        ...(values.swift_bic.trim() ? { swift_bic: compact(values.swift_bic) } : {}),
        address,
      };
    case "wire":
      return {
        country: values.country,
        currency: values.currency,
        account_holder,
        account_number: compact(values.account_number),
        swift_bic: compact(values.swift_bic),
        bank_name: values.bank_name.trim(),
        ...(values.bank_address.trim() ? { bank_address: values.bank_address.trim() } : {}),
        address,
      };
  }
}
