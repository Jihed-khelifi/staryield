import { describe, expect, it } from "vitest";

import { getLegalDocument } from "@/content/legal";
import { CREATOR_AGREEMENT_VERSION, LEGAL_VERSIONS, purchaseConsent } from "@/lib/legal/versions";

describe("LEGAL_VERSIONS", () => {
  it.each(["en", "fr", "es"] as const)("matches the documents' meta.version (%s)", (locale) => {
    expect(LEGAL_VERSIONS.terms).toBe(getLegalDocument("terms", locale).meta.version);
    expect(LEGAL_VERSIONS.privacy).toBe(getLegalDocument("privacy", locale).meta.version);
    expect(LEGAL_VERSIONS.refund).toBe(getLegalDocument("refund", locale).meta.version);
  });

  it.each(["en", "fr", "es"] as const)("CREATOR_AGREEMENT_VERSION matches the agreement's meta.version (%s)", (locale) => {
    expect(CREATOR_AGREEMENT_VERSION).toBe(getLegalDocument("creator-agreement", locale).meta.version);
  });

  it("is what a purchase sends as consent", () => {
    expect(purchaseConsent()).toEqual({ terms: LEGAL_VERSIONS.terms, privacy: LEGAL_VERSIONS.privacy, refund: LEGAL_VERSIONS.refund });
  });
});
