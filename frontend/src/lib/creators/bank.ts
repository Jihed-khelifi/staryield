/**
 * Bank detail checks, the same rules as the API (docs/creator-program.md §5 "Validation (server and client, same
 * rules)"): ABA routing checksum, US account numbers, IBAN mod-97 with the country's length, SWIFT/BIC shape.
 * Pure functions; the form schema (`lib/schemas/payout-account.ts`) builds on them.
 */
import { IBAN_LENGTHS } from "@/lib/creators/payout-currencies";

/** Upper case without spaces or dashes (how IBANs and SWIFT codes are typed and pasted). */
export function compact(value: string): string {
  return value.replace(/[\s-]+/g, "").toUpperCase();
}

/** A 9-digit ABA routing number whose weighted checksum (3, 7, 1) is a multiple of 10. */
export function isValidAbaRouting(value: string): boolean {
  const digits = value.replace(/\s+/g, "");
  if (!/^\d{9}$/.test(digits)) return false;
  const d = [...digits].map(Number);
  const sum = 3 * (d[0] + d[3] + d[6]) + 7 * (d[1] + d[4] + d[7]) + (d[2] + d[5] + d[8]);
  return sum % 10 === 0;
}

/** A US bank account number: 4 to 17 digits. */
export function isValidUsAccountNumber(value: string): boolean {
  return /^\d{4,17}$/.test(value.replace(/\s+/g, ""));
}

/** ISO 7064 mod 97-10 over the rearranged IBAN, computed in chunks (no BigInt needed). */
function mod97(rearranged: string): number {
  let remainder = 0;
  for (const char of rearranged) {
    const code = char >= "A" ? String(char.charCodeAt(0) - 55) : char;
    for (const digit of code) remainder = (remainder * 10 + Number(digit)) % 97;
  }
  return remainder;
}

/** An IBAN of a known country: its fixed length and a mod-97 remainder of 1. */
export function isValidIban(value: string): boolean {
  const iban = compact(value);
  if (!/^[A-Z]{2}\d{2}[A-Z0-9]+$/.test(iban)) return false;
  const length = IBAN_LENGTHS[iban.slice(0, 2)];
  if (length === undefined || iban.length !== length) return false;
  return mod97(iban.slice(4) + iban.slice(0, 4)) === 1;
}

/** The two-letter country an IBAN starts with, "" when it does not look like one. */
export function ibanCountry(value: string): string {
  const match = /^([A-Z]{2})\d{2}/.exec(compact(value));
  return match ? match[1] : "";
}

export const SWIFT_PATTERN = /^[A-Z]{6}[A-Z0-9]{2}([A-Z0-9]{3})?$/;

/** A SWIFT/BIC code: 8 or 11 characters. */
export function isValidSwift(value: string): boolean {
  return SWIFT_PATTERN.test(compact(value));
}

/** A non-US account number for a wire: 4 to 34 letters and digits. */
export function isValidWireAccountNumber(value: string): boolean {
  return /^[A-Za-z0-9]{4,34}$/.test(value.replace(/[\s-]+/g, ""));
}

/** "IT60 X054 2811 1010 0000 0123 456": four-character groups for display and typing. */
export function groupIban(value: string): string {
  return compact(value).replace(/(.{4})/g, "$1 ").trim();
}
