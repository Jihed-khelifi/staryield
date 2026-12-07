/**
 * Static options of the bank details form (docs/creator-program.md §5: "options are static on the client"):
 * countries, payout currencies and the IBAN countries with their fixed lengths. Never USD outside the US: an
 * international payout is a wire in the account's own currency.
 */

/** ISO 3166-1 alpha-2 codes a payout can go to; names come from `Intl.DisplayNames` in the viewer's language. */
export const PAYOUT_COUNTRIES = [
  "US", "CA", "MX", "BR", "AR", "CL", "CO", "PE", "GB", "IE", "FR", "DE", "ES", "IT", "PT", "NL", "BE", "LU", "AT", "CH",
  "LI", "DK", "SE", "NO", "FI", "IS", "PL", "CZ", "SK", "HU", "RO", "BG", "HR", "SI", "GR", "CY", "MT", "EE", "LV", "LT",
  "AU", "NZ", "SG", "HK", "JP", "KR", "IN", "AE", "SA", "IL", "TR", "ZA", "EG", "TN", "UA", "RS", "BA", "ME", "MK", "AL",
] as const;

/** Currencies an international wire can be sent in. */
export const PAYOUT_CURRENCIES = [
  "USD", "EUR", "GBP", "CAD", "AUD", "NZD", "CHF", "SEK", "NOK", "DKK", "PLN", "CZK", "HUF", "RON", "BGN", "ISK",
  "SGD", "HKD", "JPY", "KRW", "INR", "AED", "SAR", "ILS", "TRY", "ZAR", "MXN", "BRL", "ARS", "CLP", "COP", "PEN", "EGP",
] as const;

/** The currency most often used in a country, preselected when the country changes. */
const DEFAULT_CURRENCY: Record<string, string> = {
  US: "USD", CA: "CAD", MX: "MXN", BR: "BRL", AR: "ARS", CL: "CLP", CO: "COP", PE: "PEN", GB: "GBP", CH: "CHF", LI: "CHF",
  DK: "DKK", SE: "SEK", NO: "NOK", IS: "ISK", PL: "PLN", CZ: "CZK", HU: "HUF", RO: "RON", BG: "BGN", AU: "AUD", NZ: "NZD",
  SG: "SGD", HK: "HKD", JP: "JPY", KR: "KRW", IN: "INR", AE: "AED", SA: "SAR", IL: "ILS", TR: "TRY", ZA: "ZAR", EG: "EGP",
};
const EURO_COUNTRIES = new Set(["IE", "FR", "DE", "ES", "IT", "PT", "NL", "BE", "LU", "AT", "FI", "SK", "HR", "SI", "GR", "CY", "MT", "EE", "LV", "LT"]);

export function defaultCurrencyFor(country: string): string {
  if (EURO_COUNTRIES.has(country)) return "EUR";
  return DEFAULT_CURRENCY[country] ?? "EUR";
}

/** IBAN length by country (ISO 13616 registry). */
export const IBAN_LENGTHS: Readonly<Record<string, number>> = {
  AD: 24, AE: 23, AL: 28, AT: 20, AZ: 28, BA: 20, BE: 16, BG: 22, BH: 22, BR: 29, BY: 28, CH: 21, CR: 22, CY: 28, CZ: 24,
  DE: 22, DK: 18, DO: 28, EE: 20, EG: 29, ES: 24, FI: 18, FO: 18, FR: 27, GB: 22, GE: 22, GI: 23, GL: 18, GR: 27, GT: 28,
  HR: 21, HU: 28, IE: 22, IL: 23, IQ: 23, IS: 26, IT: 27, JO: 30, KW: 30, KZ: 20, LB: 28, LC: 32, LI: 21, LT: 20, LU: 20,
  LV: 21, LY: 25, MC: 27, MD: 24, ME: 22, MK: 19, MR: 27, MT: 31, MU: 30, NL: 18, NO: 15, PK: 24, PL: 28, PS: 29, PT: 25,
  QA: 29, RO: 24, RS: 22, SA: 24, SC: 31, SE: 24, SI: 19, SK: 24, SM: 27, ST: 25, SV: 28, TL: 23, TN: 24, TR: 26, UA: 29,
  VA: 22, VG: 24, XK: 20,
};

/** How a country's bank details are entered. */
export type BankKind = "ach" | "iban" | "wire";

export function bankKindFor(country: string): BankKind {
  if (country === "US") return "ach";
  return Object.hasOwn(IBAN_LENGTHS, country) ? "iban" : "wire";
}

/** Currencies offered for a country: only USD in the US, anything but USD elsewhere. */
export function currenciesFor(country: string): readonly string[] {
  return country === "US" ? ["USD"] : PAYOUT_CURRENCIES.filter((currency) => currency !== "USD");
}
