/**
 * Versions of the documents a buyer agrees to at checkout. They are sent with
 * every purchase as consent evidence (POST /credits/purchases `consent`,
 * docs/platform-extensions.md §25.2). The legal documents themselves are
 * server-only modules, so the client keeps this small copy; `versions.test.ts`
 * fails as soon as a document's `meta.version` changes without it.
 */
export const LEGAL_VERSIONS = {
  // creator program (2026-12-06): creator links and codes (Terms 4.21, 5.5, 6.1.4, 6.4, 7.2), the creator program
  // and the `sy_cr` cookie (Privacy 2.23, 3, 4, 8, 9.4, 11), creator minutes and commissions (Refund Policy).
  // Before: growth (2026-11-25). The API refuses consent dates in the future (UTC): ship on or after 2026-12-06 UTC.
  terms: "2026-12-06",
  privacy: "2026-12-06",
  refund: "2026-12-06",
} as const;

/**
 * Version of the Creator Program Agreement a creator accepts in the portal (`POST /me/creator/accept`). It is not part
 * of the purchase consent. It must equal `domain.CreatorAgreementVersion` in the API and the agreement's `meta.version`
 * (`versions.test.ts`).
 */
export const CREATOR_AGREEMENT_VERSION = "2026-12-06";

export type LegalConsent = { terms: string; privacy: string; refund: string };

/** The consent payload of a purchase: the versions on screen when the buyer ticked the box. */
export function purchaseConsent(): LegalConsent {
  return { ...LEGAL_VERSIONS };
}
