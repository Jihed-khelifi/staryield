/**
 * Versions of the documents a buyer agrees to at checkout. They are sent with
 * every purchase as consent evidence (POST /credits/purchases `consent`,
 * docs/platform-extensions.md §25.2). The legal documents themselves are
 * server-only modules, so the client keeps this small copy; `versions.test.ts`
 * fails as soon as a document's `meta.version` changes without it.
 */
export const LEGAL_VERSIONS = {
  // V3 directory ordering, theme preference and top-up flow.
  terms: "2026-12-14",
  privacy: "2026-12-14",
  refund: "2026-12-14",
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
