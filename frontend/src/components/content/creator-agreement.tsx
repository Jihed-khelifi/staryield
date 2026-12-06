import type { Locale } from "@/i18n/config";
import { LegalDocument } from "@/components/content/legal/legal-document";

/**
 * The Creator Program Agreement (docs/creator-program.md §12): a public page an admin, a lawyer or a creator reads
 * without an account. The text lives in src/content/legal/creator-agreement/{en,es,fr}.ts.
 */
export default function CreatorAgreement({ locale }: { locale: Locale }) {
  return <LegalDocument id="creator-agreement" locale={locale} />;
}
