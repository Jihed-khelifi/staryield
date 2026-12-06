import { describe, expect, it } from "vitest";

import { TAX_FORM_MAX_BYTES } from "@/lib/api/creators";
import { canCancel, fittingDurations, minutesUntilStartWindow, startWindow } from "@/lib/creators/booking";
import { bankKindFor, currenciesFor, defaultCurrencyFor } from "@/lib/creators/payout-currencies";
import { joinReturnPath, navPath, partnersPath, partnersScreen } from "@/lib/creators/routes";
import { taxFileProblem } from "@/lib/creators/tax-file";
import { differsFromItaly, formatItalyTime, formatMoney, formatMoneyWhole, formatRate, italyDay, percentOf } from "@/lib/creators/format";
import { qrMatrix, qrPath, qrViewBoxSize } from "@/lib/creators/qr";
import { postSlug } from "@/lib/schemas/creator-link";

describe("booking rules", () => {
  const start = "2026-12-10T15:00:00Z";
  const at = (iso: string) => Date.parse(iso);
  it("opens the start window 10 minutes before and closes it 15 minutes after", () => {
    expect(startWindow(start, at("2026-12-10T14:49:59Z"))).toBe("early");
    expect(startWindow(start, at("2026-12-10T14:50:00Z"))).toBe("open");
    expect(startWindow(start, at("2026-12-10T15:15:00Z"))).toBe("open");
    expect(startWindow(start, at("2026-12-10T15:15:01Z"))).toBe("late");
  });
  it("counts the minutes until the window opens", () => {
    expect(minutesUntilStartWindow(start, at("2026-12-10T14:00:00Z"))).toBe(50);
    expect(minutesUntilStartWindow(start, at("2026-12-10T14:49:30Z"))).toBe(1);
    expect(minutesUntilStartWindow(start, at("2026-12-10T15:00:00Z"))).toBe(0);
  });
  it("cancels only booked readings before their start", () => {
    expect(canCancel({ status: "booked", starts_at: start }, at("2026-12-10T14:59:00Z"))).toBe(true);
    expect(canCancel({ status: "booked", starts_at: start }, at("2026-12-10T15:00:01Z"))).toBe(false);
    expect(canCancel({ status: "cancelled", starts_at: start }, 0)).toBe(false);
  });
  it("keeps the durations that fit", () => {
    expect(fittingDurations([30, 10, 20], 20)).toEqual([10, 20]);
    expect(fittingDurations([10, 20], 5)).toEqual([]);
  });
});

describe("payout countries", () => {
  it("chooses the bank form by country and never offers USD abroad", () => {
    expect(bankKindFor("US")).toBe("ach");
    expect(bankKindFor("DE")).toBe("iban");
    expect(bankKindFor("JP")).toBe("wire");
    expect(currenciesFor("US")).toEqual(["USD"]);
    expect(currenciesFor("DE")).not.toContain("USD");
    expect(defaultCurrencyFor("FR")).toBe("EUR");
    expect(defaultCurrencyFor("GB")).toBe("GBP");
  });
});

describe("portal routes", () => {
  it("builds paths", () => {
    expect(partnersPath("fr")).toBe("/fr/partners");
    expect(partnersPath("en", "links")).toBe("/en/partners/links");
    expect(navPath("es", "dashboard")).toBe("/es/partners");
    expect(navPath("es", "payouts")).toBe("/es/partners/payouts");
    expect(joinReturnPath("en", "a b")).toBe("/en/partners/join?token=a+b");
  });
  it("recognises partner screens", () => {
    expect(partnersScreen(["partners"])).toBe("dashboard");
    expect(partnersScreen(["partners", "book"])).toBe("book");
    expect(partnersScreen(["partners", "nope"])).toBeNull();
    expect(partnersScreen(["partners", "links", "x"])).toBeNull();
    expect(partnersScreen(["credits"])).toBeNull();
  });
});

describe("tax form files", () => {
  const file = (name: string, size: number, type = "") => ({ name, size, type });
  it("accepts PDF, JPEG and PNG up to 10 MB, by MIME type or extension", () => {
    expect(taxFileProblem(file("w8.pdf", 1000, "application/pdf"))).toBeNull();
    expect(taxFileProblem(file("scan.JPG", 1000))).toBeNull();
    expect(taxFileProblem(file("scan.png", TAX_FORM_MAX_BYTES, "image/png"))).toBeNull();
  });
  it("names the first problem", () => {
    expect(taxFileProblem(file("a.pdf", 0, "application/pdf"))).toBe("empty");
    expect(taxFileProblem(file("a.pdf", TAX_FORM_MAX_BYTES + 1, "application/pdf"))).toBe("too_large");
    expect(taxFileProblem(file("a.docx", 10))).toBe("type");
    expect(taxFileProblem(file("a.pdf", 10, "text/html"))).toBe("type");
  });
});

describe("formatting", () => {
  it("formats money, rates and shares", () => {
    expect(formatMoney(27400, "en")).toBe("$274.00");
    expect(formatMoneyWhole(150000, "en")).toBe("$1,500");
    expect(formatMoneyWhole(150050, "en")).toBe("$1,500.50");
    expect(formatRate(0.08, "en")).toBe("8.0%");
    expect(percentOf(1, 4)).toBe(25);
    expect(percentOf(1, 0)).toBe(0);
  });
  it("uses Italy time for days and clock times", () => {
    expect(italyDay("2026-12-10T23:30:00Z")).toBe("2026-12-11");
    expect(formatItalyTime("2026-12-10T15:00:00Z", "en")).toBe("16:00");
    expect(differsFromItaly("2026-12-10T15:00:00Z", "Europe/Rome")).toBe(false);
    expect(differsFromItaly("2026-12-10T15:00:00Z", "America/New_York")).toBe(true);
    expect(differsFromItaly("2026-12-10T15:00:00Z", undefined)).toBe(false);
  });
});

describe("QR codes", () => {
  it("makes a square matrix and an SVG path with a quiet zone", () => {
    const m = qrMatrix("https://staryield.net/r/luna");
    expect(m.length).toBeGreaterThanOrEqual(21);
    expect(m.every((row) => row.length === m.length)).toBe(true);
    expect(qrViewBoxSize(m)).toBe(m.length + 8);
    expect(qrPath(m)).toMatch(/^M\d/);
  });
});

describe("post slugs", () => {
  it("mirrors the server's slug", () => {
    expect(postSlug("Full moon tarot pull · 15 Dec")).toBe("full-moon-tarot-pull-15-dec");
    expect(postSlug("Éclipse   été!")).toBe("eclipse-ete");
    expect(postSlug("***")).toBe("");
    expect(postSlug("a".repeat(80)).length).toBeLessThanOrEqual(48);
  });
});
