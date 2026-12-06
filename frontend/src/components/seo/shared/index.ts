/**
 * The SEO shared components (Figma "00 · SEO shared components", 1383:2847).
 * Server-friendly: only the e-mail capture is a client component. Content is
 * passed in as already translated props, so a page composes them from its own
 * dictionary. Structured data: `SeoFaqBlock` emits FAQPage itself; for the
 * breadcrumb trail use `breadcrumbJsonLd` (lib/seo/jsonld) with the same items.
 */
export { Kicker } from "@/components/seo/shared/kicker";
export { SeoAuthorBox } from "@/components/seo/shared/seo-author-box";
export { SeoBreadcrumbs, type BreadcrumbItem } from "@/components/seo/shared/seo-breadcrumbs";
export { SeoButton } from "@/components/seo/shared/seo-button";
export { SeoContentSection } from "@/components/seo/shared/seo-content-section";
export { SeoEmailCapture } from "@/components/seo/shared/seo-email-capture";
export { SeoFaqBlock } from "@/components/seo/shared/seo-faq-block";
export { SeoKeywordChips } from "@/components/seo/shared/seo-keyword-chips";
export { SeoLiveReadingCta, type LiveReadingCtaVariant } from "@/components/seo/shared/seo-live-reading-cta";
export { SeoQuickAnswer } from "@/components/seo/shared/seo-quick-answer";
export { SeoReaderQuote } from "@/components/seo/shared/seo-reader-quote";
export { SeoRelatedCard } from "@/components/seo/shared/seo-related-card";
export { SeoTableOfContents, type TocItem } from "@/components/seo/shared/seo-table-of-contents";
export { SeoToolEmbed, type SeoImage } from "@/components/seo/shared/seo-tool-embed";
