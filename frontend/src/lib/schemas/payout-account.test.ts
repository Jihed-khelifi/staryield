import { describe, expect, it } from "vitest";

import { createTranslateCopy } from "@/i18n/translate-copy";
import { emptyPayoutAccountForm, payoutAccountSchema, regionRequired, toPayoutInput, type PayoutAccountFormValues } from "@/lib/schemas/payout-account";

const schema = payoutAccountSchema(createTranslateCopy({}));
const address = { line1: "1 Main St", line2: "", city: "Austin", region: "TX", postal_code: "73301", country: "US" };
const us = (over: Partial<PayoutAccountFormValues> = {}): PayoutAccountFormValues => ({
  ...emptyPayoutAccountForm("US"),
  password: "Correct-horse-1",
  account_holder: "Luna Vega",
  routing_number: "021000021",
  account_number: "123456789",
  address,
  ...over,
});
const de = (over: Partial<PayoutAccountFormValues> = {}): PayoutAccountFormValues => ({
  ...emptyPayoutAccountForm("DE"),
  currency: "EUR",
  password: "Correct-horse-1",
  account_holder: "Luna Vega",
  iban: "DE89 3704 0044 0532 0130 00",
  address: { ...address, country: "DE", city: "Berlin" },
  ...over,
});
const errors = async (values: PayoutAccountFormValues) => {
  try {
    await schema.validate(values, { abortEarly: false });
    return [];
  } catch (e) {
    return [...new Set((e as { inner: { path: string }[] }).inner.map((i) => i.path))].sort();
  }
};

describe("payout account schema", () => {
  it("accepts a US ACH account and an IBAN account", async () => {
    expect(await errors(us())).toEqual([]);
    expect(await errors(de())).toEqual([]);
  });

  it("needs the state of a US address, as the API, and leaves it optional elsewhere", async () => {
    expect(await errors(us({ address: { ...address, region: "" } }))).toEqual(["address.region"]);
    expect(await errors(us({ address: { ...address, region: "T" } }))).toEqual(["address.region"]);
    expect(await errors(de({ address: { ...address, country: "DE", city: "Berlin", region: "" } }))).toEqual([]);
    expect(regionRequired("US")).toBe(true);
    expect(regionRequired("DE")).toBe(false);
  });

  it("checks the ABA checksum and account length for US accounts", async () => {
    expect(await errors(us({ routing_number: "021000022" }))).toEqual(["routing_number"]);
    expect(await errors(us({ account_number: "123" }))).toEqual(["account_number"]);
  });

  it("never allows USD outside the US, and only USD inside it", async () => {
    expect(await errors(de({ currency: "USD" }))).toEqual(["currency"]);
    expect(await errors(us({ currency: "EUR" }))).toEqual(["currency"]);
  });

  it("checks the IBAN checksum and that it belongs to the bank's country", async () => {
    expect(await errors(de({ iban: "DE89370400440532013001" }))).toEqual(["iban"]);
    expect(await errors(de({ iban: "FR1420041010050500013M02606" }))).toEqual(["iban"]);
  });

  it("requires account number, SWIFT and bank name for other countries", async () => {
    const jp = { ...emptyPayoutAccountForm("JP"), password: "Correct-horse-1", currency: "JPY", account_holder: "Luna Vega", address: { ...address, country: "JP" } };
    expect(await errors(jp)).toEqual(["account_number", "bank_name", "swift_bic"]);
    expect(await errors({ ...jp, account_number: "1234567", swift_bic: "BOTKJPJT", bank_name: "MUFG" })).toEqual([]);
    expect(await errors({ ...jp, account_number: "1234567", swift_bic: "BAD", bank_name: "MUFG" })).toEqual(["swift_bic"]);
  });

  it("requires the current password", async () => {
    expect(await errors(us({ password: "" }))).toEqual(["password"]);
  });

  it("requires the holder and the address", async () => {
    expect(await errors(us({ account_holder: "", address: { ...address, line1: "", city: "", postal_code: "" } }))).toEqual([
      "account_holder",
      "address.city",
      "address.line1",
      "address.postal_code",
    ]);
  });
});

describe("toPayoutInput", () => {
  it("sends only the fields of the bank kind, compacted", () => {
    expect(toPayoutInput(us({ routing_number: "021 000 021", address: { ...address, line2: " " } }))).toEqual({
      password: "Correct-horse-1",
      country: "US",
      currency: "USD",
      account_holder: "Luna Vega",
      routing_number: "021000021",
      account_number: "123456789",
      account_type: "checking",
      address: { line1: "1 Main St", city: "Austin", region: "TX", postal_code: "73301", country: "US" },
    });
    const iban = toPayoutInput(de());
    expect(iban).toMatchObject({ country: "DE", currency: "EUR", iban: "DE89370400440532013000" });
    expect("swift_bic" in iban).toBe(false);
    expect("routing_number" in iban).toBe(false);
  });
});
