import { describe, expect, it } from "vitest";

import { compact, groupIban, ibanCountry, isValidAbaRouting, isValidIban, isValidSwift, isValidUsAccountNumber, isValidWireAccountNumber } from "@/lib/creators/bank";

describe("ABA routing numbers", () => {
  it.each(["021000021", "011000015", "121000248"])("accepts %s", (v) => expect(isValidAbaRouting(v)).toBe(true));
  it.each(["021000022", "12345678", "1234567890", "abcdefghi", "", "000000001"])("rejects %s", (v) => expect(isValidAbaRouting(v)).toBe(false));
  it("ignores spaces", () => expect(isValidAbaRouting("021 000 021")).toBe(true));
});

describe("US account numbers", () => {
  it.each(["1234", "12345678901234567", "000123456"])("accepts %s", (v) => expect(isValidUsAccountNumber(v)).toBe(true));
  it.each(["123", "123456789012345678", "12ab", ""])("rejects %s", (v) => expect(isValidUsAccountNumber(v)).toBe(false));
});

describe("IBAN", () => {
  it.each(["GB82WEST12345698765432", "DE89370400440532013000", "FR1420041010050500013M02606", "IT60X0542811101000000123456", "ES9121000418450200051332"])("accepts %s", (v) =>
    expect(isValidIban(v)).toBe(true),
  );
  it("accepts a pasted, spaced, lower-case Iban", () => expect(isValidIban("gb82 west 1234 5698 7654 32")).toBe(true));
  it.each(["GB82WEST12345698765433", "DE89370400440532013001", "DE8937040044053201300", "XX0012345678", "1234", "", "IT60X054281110100000012345"])("rejects %s", (v) =>
    expect(isValidIban(v)).toBe(false),
  );
  it("reads the country and groups by four", () => {
    expect(ibanCountry("it60 x054")).toBe("IT");
    expect(ibanCountry("nope")).toBe("");
    expect(groupIban("IT60X0542811101000000123456")).toBe("IT60 X054 2811 1010 0000 0123 456");
    expect(compact(" de89-3704 ")).toBe("DE893704");
  });
});

describe("SWIFT/BIC and wire account numbers", () => {
  it.each(["DEUTDEFF", "DEUTDEFF500", "chasus33", "NWBKGB2L"])("accepts %s", (v) => expect(isValidSwift(v)).toBe(true));
  it.each(["DEUTDEF", "DEUTDEFF50", "12345678", "DEUTDEFF5000", ""])("rejects %s", (v) => expect(isValidSwift(v)).toBe(false));
  it("checks wire account numbers", () => {
    expect(isValidWireAccountNumber("12-34 5678")).toBe(true);
    expect(isValidWireAccountNumber("123")).toBe(false);
    expect(isValidWireAccountNumber("a".repeat(35))).toBe(false);
    expect(isValidWireAccountNumber("12$4567")).toBe(false);
  });
});
