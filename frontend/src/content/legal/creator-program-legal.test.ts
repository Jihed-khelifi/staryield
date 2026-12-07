import { describe, expect, it } from "vitest";

import { getLegalDocument, legalAnchorIds, legalDocuments } from "@/content/legal";
import type { LegalBlock, LegalDocumentContent } from "@/content/legal/types";
import { numberTokens } from "@/content/validate";
import { CREATOR_AGREEMENT_VERSION, LEGAL_VERSIONS } from "@/lib/legal/versions";

/**
 * Creator program release (2026-12-06, docs/creator-program.md §1, §11, §12): Terms 4.21 and 5.5 (creator links and
 * codes, sponsored content), 6.1.4, 6.4 and 7.2; Privacy Policy 2.23, section 3 rows, section 4, 8, 9.4 and the `sy_cr`
 * cookie in section 11; Refund Policy (creator minutes, commissions reversed); and the new Creator Program Agreement.
 * No existing clause was renumbered or removed: every addition has its own anchor. The three documents are re-dated
 * 2026-12-06 together with LEGAL_VERSIONS (the purchase consent); the agreement carries CREATOR_AGREEMENT_VERSION.
 */
const locales = ["en", "fr", "es"] as const;
type Locale = (typeof locales)[number];

const textOf = (block: LegalBlock): string =>
  block.type === "p" || block.type === "callout"
    ? block.text
    : block.type === "ul" || block.type === "ol"
      ? block.items.join("\n")
      : block.type === "table"
        ? [...block.head, ...block.rows.flat()].join("\n")
        : block.type === "button"
          ? block.label
          : "title" in block
            ? block.title
            : "";
const everything = (doc: LegalDocumentContent) => [...doc.intro, ...doc.sections.flatMap((s) => s.blocks)].map(textOf).join("\n");
const allBlocks = (doc: LegalDocumentContent) => doc.sections.flatMap((s) => s.blocks);
const section = (doc: LegalDocumentContent, id: string) => {
  const found = doc.sections.find((s) => s.id === id);
  if (!found) throw new Error(`no section ${id}`);
  return found;
};
const heading = (doc: LegalDocumentContent, id: string) => allBlocks(doc).find((b) => (b.type === "h3" || b.type === "h4") && b.id === id);

describe("creator program legal versions", () => {
  it("LEGAL_VERSIONS is 2026-12-06 for the three documents and the agreement has its own version", () => {
    expect(LEGAL_VERSIONS).toEqual({ terms: "2026-12-06", privacy: "2026-12-06", refund: "2026-12-06" });
    expect(CREATOR_AGREEMENT_VERSION).toBe("2026-12-06");
  });

  it.each(locales)("%s: the four documents are dated 2026-12-06", (l) => {
    for (const doc of ["terms", "privacy", "refund", "creator-agreement"] as const)
      expect(legalDocuments[doc][l].meta).toMatchObject({ version: "2026-12-06", effective: "2026-12-06", lastUpdated: "2026-12-06" });
  });
});

describe("Terms of Use: creator links and codes", () => {
  const NEW_TERMS: [string, string][] = [
    ["creator-links-and-codes", "4.21"],
    ["creator-how-linked", "4.21.1"],
    ["creator-bonus-minutes", "4.21.2"],
    ["creator-code-rules", "4.21.3"],
    ["creator-abuse", "4.21.4"],
    ["creator-partner-readings", "4.21.5"],
    ["creator-changes", "4.21.6"],
    ["creators-and-sponsored-content", "5.5"],
  ];

  it.each(locales)("%s: every addition has its anchor and clause number, and nothing existing moved", (l) => {
    const doc = legalDocuments.terms[l];
    for (const [id, n] of NEW_TERMS) expect(heading(doc, id), `${l} #${id}`).toMatchObject({ n });
    // Existing numbering the rest of the product links to.
    expect(heading(doc, "referral-program")).toMatchObject({ n: "4.20" });
    expect(heading(doc, "free-trials-and-promotional-offers")).toMatchObject({ n: "6.1.4" });
    expect(heading(doc, "advisor-earnings-and-withdrawals")).toMatchObject({ n: "6.4" });
    expect(heading(doc, "chargebacks-and-payment-disputes")).toMatchObject({ n: "6.3.2" });
    expect(doc.sections.map((s) => s.n)).toEqual(Array.from({ length: 16 }, (_, i) => String(i + 1)));
  });

  const FACTS: Record<Locale, Record<string, RegExp[]>> = {
    en: {
      "creator-bonus-minutes": [/bonus free chat minutes/, /in addition to the standard welcome offer/, /currently 5 minutes/, /no cash value/, /refunded/, /without entering a code does not give you bonus minutes/],
      "creator-code-rules": [/one creator code per Account/, /only before your first purchase of Credits/, /cannot be added or changed/],
      "creator-abuse": [/inviting yourself/, /coupon, deal or voucher websites/, /paying or rewarding people to sign up/, /refuse, withhold, void or remove bonus minutes/],
      "creator-partner-readings": [/not a purchase/, /Staryield, not the creator, pays the advisor/, /entertainment purposes only/],
      "creators-and-sponsored-content": [/independent third parties/, /commission on purchases of Credits/, /is the creator’s own/, /these Terms prevail/],
    },
    fr: {
      "creator-bonus-minutes": [/minutes de chat offertes en bonus/, /en plus de l’offre de bienvenue standard/, /actuellement de 5 minutes/, /aucune valeur monétaire/, /remboursées/, /sans saisir de code ne vous donne pas de minutes bonus/],
      "creator-code-rules": [/un seul code de créateur par Compte/, /qu’avant votre premier achat de Crédits/, /ne peut plus être ajouté ni modifié/],
      "creator-abuse": [/en vous invitant vous-même/, /sites de coupons, de bons plans ou de bons de réduction/, /payant ou en récompensant des personnes/, /refuser, retenir, annuler ou retirer les minutes bonus/],
      "creator-partner-readings": [/n’est pas un achat/, /Staryield, et non le créateur, rémunère le conseiller/, /à des fins de divertissement uniquement/],
      "creators-and-sponsored-content": [/tiers indépendants/, /commission sur les achats de Crédits/, /lui est propre/, /les présentes Conditions prévalent/],
    },
    es: {
      "creator-bonus-minutes": [/minutos de chat gratuitos de bonificación/, /además de la oferta de bienvenida estándar/, /actualmente es de 5 minutos/, /no tienen valor en efectivo/, /reembolsarse/, /sin introducir un código no le da minutos de bonificación/],
      "creator-code-rules": [/un solo código de creador por Cuenta/, /solo puede introducirlo antes de su primera compra de Créditos/, /ya no puede añadirse ni modificarse/],
      "creator-abuse": [/invitándose a sí mismo/, /sitios web de cupones, ofertas o vales/, /pagando o recompensando a personas para que se registren/, /rechazar, retener, anular o retirar los minutos de bonificación/],
      "creator-partner-readings": [/no es una compra/, /Staryield, y no el creador, paga al asesor/, /solo para fines de entretenimiento/],
      "creators-and-sponsored-content": [/terceros independientes/, /comisión por las compras de Créditos/, /es propio del creador/, /prevalecen estos Términos/],
    },
  };

  it.each(locales)("%s: each clause says what the creator rules say", (l) => {
    const doc = legalDocuments.terms[l];
    for (const [id, facts] of Object.entries(FACTS[l])) {
      const blocks = allBlocks(doc);
      const start = blocks.findIndex((b) => (b.type === "h3" || b.type === "h4") && b.id === id);
      expect(start, `${l} #${id}`).toBeGreaterThan(-1);
      const end = blocks.findIndex((b, i) => i > start && (b.type === "h3" || b.type === "h4"));
      const text = blocks.slice(start + 1, end < 0 ? undefined : end).map(textOf).join("\n");
      for (const fact of facts) expect(text, `${l} #${id}`).toMatch(fact);
    }
  });

  it.each(locales)("%s: advisor earnings follow the individually agreed commission, partner readings are paid by Staryield", (l) => {
    const text = section(legalDocuments.terms[l], "credits-payments-and-refunds")
      .blocks.map(textOf)
      .join("\n");
    const patterns: Record<Locale, RegExp[]> = {
      en: [/commission that Staryield and you agree individually/, /shown in your account/, /Partner readings\. When a creator has booked/, /Staryield pays for it, not the creator/],
      fr: [/commission de la plateforme que Staryield et vous convenez individuellement/, /indiquée dans votre compte/, /Consultations partenaires\. Lorsqu’un créateur a réservé/, /c’est Staryield, et non le créateur, qui la rémunère/],
      es: [/comisión de la plataforma que Staryield y usted acuerdan individualmente/, /se muestra en su cuenta/, /Consultas para socios\. Cuando un creador ha reservado/, /la paga Staryield, y no el creador/],
    };
    for (const pattern of patterns[l]) expect(text, l).toMatch(pattern);
  });

  it.each(locales)("%s: the creator bonus minutes are listed with the other free minutes (6.1.4) and in prohibited conduct (7.2)", (l) => {
    const doc = legalDocuments.terms[l];
    const credits = section(doc, "credits-payments-and-refunds").blocks.map(textOf).join("\n");
    expect(credits).toContain("#creator-bonus-minutes");
    const conduct = section(doc, "user-representations-and-restrictions").blocks.map(textOf).join("\n");
    expect(conduct).toContain("#creator-links-and-codes");
  });
});

describe("Privacy Policy: the creator program", () => {
  it.each(locales)("%s: section 2.23 exists after 2.22 and the sy_cr cookie is in the cookie table", (l) => {
    const doc = legalDocuments.privacy[l];
    expect(heading(doc, "creator-program")).toMatchObject({ n: "2.23" });
    const ids = legalAnchorIds(doc);
    expect(ids.indexOf("creator-program")).toBeGreaterThan(ids.indexOf("email-delivery-records"));
    const cookies = section(doc, "cookies").blocks.find((b) => b.type === "table");
    const row = cookies?.type === "table" ? cookies.rows.find((r) => r[0] === "sy_cr") : undefined;
    expect(row, l).toBeDefined();
    // Cookie, 30 days, a creator-attribution category of its own (never "Essential" or "Analytics").
    expect(row?.[1]).toBe("Cookie");
    expect(numberTokens(row?.[3] ?? "")).toEqual(["30"]);
    expect(row?.[4]).toBe({ en: "Creator attribution", fr: "Attribution de créateur", es: "Atribución de creador" }[l]);
    expect(section(doc, "cookies").blocks.map(textOf).join("\n")).toContain("(sy_cr)");
    // Not set when marketing attribution is refused or the browser sends Global Privacy Control (the API honours both).
    expect(section(doc, "cookies").blocks.map(textOf).join("\n")).toMatch(
      { en: /turned off marketing attribution/, fr: /désactivé l’attribution marketing/, es: /desactivado la atribución de marketing/ }[l],
    );
    expect(section(doc, "cookies").blocks.map(textOf).join("\n")).toContain("Global Privacy Control");
  });

  const FACTS: Record<Locale, RegExp[]> = {
    en: [
      /W-9 or W-8BEN/, /encrypted/, /keyed hash of the IP address/, /sy_cr/, /90 days or 12 months/, /Creators never receive your data/,
      /only counts and totals/, /initials of the clients/, /last four digits and country/, /Mercury/, /PayPal or Wise/, /7 years/, /creator\.json/,
      /do not make decisions with legal or similarly significant effects by automated means alone/,
    ],
    fr: [
      /W-9 ou W-8BEN/, /chiffrées/, /empreinte à clé de l’adresse IP/, /sy_cr/, /90 jours ou 12 mois/, /Les créateurs ne reçoivent jamais vos données/,
      /que des nombres et des totaux/, /initiales des clients/, /quatre derniers chiffres et le pays/, /Mercury/, /PayPal ou Wise/, /7 ans/, /creator\.json/,
      /Nous ne prenons pas de décisions produisant des effets juridiques ou significatifs de façon similaire par des moyens exclusivement automatisés/,
    ],
    es: [
      /W-9 o W-8BEN/, /cifrados/, /hash con clave de la dirección IP/, /sy_cr/, /90 días o 12 meses/, /Los creadores nunca reciben sus datos/,
      /solo ven recuentos y totales/, /iniciales de los clientes/, /últimos cuatro dígitos y el país/, /Mercury/, /PayPal o Wise/, /7 años/, /creator\.json/,
      /No adoptamos decisiones con efectos jurídicos o significativos similares únicamente por medios automatizados/,
    ],
  };
  it.each(locales)("%s: section 2.23 describes the data, what each person sees, fraud checks, processors and retention", (l) => {
    const doc = legalDocuments.privacy[l];
    const blocks = allBlocks(doc);
    const start = blocks.findIndex((b) => b.type === "h3" && b.id === "creator-program");
    const text = blocks.slice(start + 1, start + 8).map(textOf).join("\n");
    for (const fact of FACTS[l]) expect(text, l).toMatch(fact);
  });

  it.each(locales)("%s: processors, retention, US notice, legal bases and staff passkeys are covered", (l) => {
    const doc = legalDocuments.privacy[l];
    expect(section(doc, "how-we-share-your-personal-data").blocks.map(textOf).join("\n")).toContain("Mercury");
    expect(section(doc, "data-retention").blocks.map(textOf).join("\n")).toContain("(sy_cr)");
    expect(section(doc, "privacy-notice-for-u-s-residents").blocks.map(textOf).join("\n")).toContain("Mercury");
    const bases = section(doc, "purposes-and-legal-bases-for-processing-your-personal-data").blocks.map(textOf).join("\n");
    expect(bases).toContain("W-9");
    expect(bases).toContain("W-8BEN");
    expect(section(doc, "cookies").blocks.map(textOf).join("\n")).toMatch(/passkey/i);
  });
});

describe("Refund Policy: creator minutes and commissions", () => {
  it.each(locales)("%s: creator-code and partner minutes are not refundable, refunds reverse the creator commission", (l) => {
    const doc = legalDocuments.refund[l];
    expect(heading(doc, "refund-creator-minutes")).toBeDefined();
    const minutes = section(doc, "bonus-and-promotional-credits").blocks.map(textOf).join("\n");
    const approved = section(doc, "approved-refunds").blocks.map(textOf).join("\n");
    const patterns: Record<Locale, [RegExp, RegExp]> = {
      en: [/not independently refundable[\s\S]*partner readings is complimentary and is not a purchase/, /reverses the commission that the creator earned/],
      fr: [/pas remboursables à titre autonome[\s\S]*consultations partenaires est offert et ne constitue pas un achat/, /annule la commission que le créateur avait gagnée/],
      es: [/no son reembolsables de forma independiente[\s\S]*consultas para socios es gratuito y no es una compra/, /anula la comisión que el creador ganó/],
    };
    expect(minutes).toMatch(patterns[l][0]);
    expect(approved).toMatch(patterns[l][1]);
    // The customer's refund is unchanged by the creator's commission.
    expect(approved).toMatch({ en: /does not change the amount we refund you/, fr: /ne modifie ni le montant que nous vous remboursons/, es: /no cambia el importe que le reembolsamos/ }[l]);
  });
});

describe("Creator Program Agreement", () => {
  const SECTION_IDS = [
    "parties-and-status", "enrollment-and-eligibility", "links-codes-and-attribution", "commission", "approval-reversals-and-clawbacks",
    "milestone-bonuses", "payouts", "taxes", "reading-credits", "content-rules-and-disclosure", "brand-license", "fraud-holds-and-investigations",
    "data-protection", "changes-to-this-agreement", "term-and-termination", "liability-and-indemnity", "governing-law-and-disputes", "general", "contact",
  ];

  it.each(locales)("%s: has every section the program requires, in order, numbered 1 to 19", (l) => {
    const doc = getLegalDocument("creator-agreement", l);
    expect(doc.sections.map((s) => s.id)).toEqual(SECTION_IDS);
    expect(doc.sections.map((s) => s.n)).toEqual(SECTION_IDS.map((_, i) => String(i + 1)));
    expect(doc.policy).toBeUndefined();
    expect(doc.meta.title).toBe({ en: "Creator Program Agreement", fr: "Contrat du programme créateurs", es: "Acuerdo del programa de creadores" }[l]);
  });

  it.each(locales)("%s: states the program numbers of docs/creator-program.md §1", (l) => {
    const text = everything(getLegalDocument("creator-agreement", l));
    const numbers = numberTokens(text);
    // 20 % commission, 90 days / 12 months (365), 30-day cookie and approval, 60 reading minutes, 18+, minimums 20 / 50,
    // milestones 500→50, 1,500→150, 5,000→500, 12-month liability look-back, 7-year tax retention, FTC 16 CFR Part 255, 1099.
    for (const n of ["20", "90", "12", "365", "30", "60", "18", "50", "500", "1500", "150", "5000", "7", "16", "255", "1099"]) expect(numbers, `${l} ${n}`).toContain(n);
    for (const token of ["W-9", "W-8BEN", "partners@staryield.net", "30 N Gould St"]) expect(text, l).toContain(token);
  });

  const CLAUSES: Record<Locale, Record<string, RegExp[]>> = {
    en: {
      "independent-contractor": [/independent contractor/, /makes you our employee, agent, partner/, /no authority to speak for us or to bind us/],
      "how-attribution-works": [/for 30 days/, /last click wins/, /overrides the cookie/, /The attribution is permanent/],
      "existing-customers": [/only by entering your code/, /never completed a purchase/, /never attributes an existing customer/],
      rate: [/default rate is 20 % of net sales/, /individually agreed terms shown in your creator portal prevail/, /time of the customer’s payment/],
      "net-sales": [/minus refunds and chargebacks/, /payment processing fees and the payments to advisors, are not deducted/],
      "what-earns-commission": [/one-time purchases/, /no subscriptions or automatic top-ups/, /free minutes, welcome offers, bonus minutes/],
      "pending-and-approved": [/pending when the customer’s payment succeeds/, /approved automatically 30 days after the payment/],
      clawbacks: [/deducted from your next payout/, /carry it forward/],
      "payout-schedule": [/once a month, on the 1st/, /\$20 for creators in the United States and \$50/, /rolls over/],
      "payout-methods": [/ACH transfer in US dollars/, /international wire in the local currency/, /do not pay in US dollars abroad/],
      "bank-details": [/accurate, current bank details/, /encrypted/],
      "disclosure": [/16 CFR Part 255/, /#ad/, /paid partnership/, /conspicuously/],
      "prohibited-conduct": [/under 18/, /spam/, /paid search or social advertising on Staryield’s name/, /coupon, deal, voucher or cashback/, /refer yourself/, /in return for a sign-up/],
    },
    fr: {
      "independent-contractor": [/prestataire indépendant/, /employé, agent, associé/, /aucun pouvoir de parler en notre nom ni de nous engager/],
      "how-attribution-works": [/pour 30 jours/, /le dernier clic l’emporte/, /prévaut sur le cookie/, /L’attribution est définitive/],
      "existing-customers": [/qu’en saisissant votre code/, /jamais effectué d’achat/, /n’attribue jamais un client existant/],
      rate: [/taux par défaut est de 20 % des ventes nettes/, /conditions convenues individuellement et affichées dans votre portail de créateur prévalent/, /au moment du paiement du client/],
      "net-sales": [/déduction faite des remboursements et des rétrofacturations/, /frais de traitement des paiements et la rémunération des conseillers, ne sont pas déduits/],
      "what-earns-commission": [/achats uniques/, /ni abonnements ni rechargements automatiques/, /minutes offertes, les offres de bienvenue, les minutes bonus/],
      "pending-and-approved": [/en attente lorsque le paiement du client aboutit/, /approuvée automatiquement 30 jours après le paiement/],
      clawbacks: [/déduite de votre prochain paiement/, /nous le reportons/],
      "payout-schedule": [/une fois par mois, le 1er du mois/, /20 \$ pour les créateurs aux États-Unis et de 50 \$/, /reporté au mois suivant/],
      "payout-methods": [/virement ACH en dollars américains/, /virement international dans la devise locale/, /ne payons pas en dollars américains à l’étranger/],
      "bank-details": [/coordonnées bancaires exactes et à jour/, /chiffrées/],
      "disclosure": [/16 CFR Part 255/, /#pub/, /partenariat rémunéré/, /claire et visible/],
      "prohibited-conduct": [/moins de 18 ans/, /spam/, /publicité payante dans les moteurs de recherche ou sur les réseaux sociaux sur le nom ou la marque de Staryield/, /coupons, de bons plans, de bons de réduction ou de cashback/, /vous parrainer vous-même/, /en échange d’une inscription/],
    },
    es: {
      "independent-contractor": [/contratista independiente/, /empleado, agente, socio/, /no tiene autoridad para hablar en nuestro nombre ni para obligarnos/],
      "how-attribution-works": [/durante 30 días/, /gana el último clic/, /prevalece sobre la cookie/, /La atribución es permanente/],
      "existing-customers": [/introduciendo su código/, /nunca ha completado una compra/, /nunca atribuye a un cliente existente/],
      rate: [/tasa por defecto es del 20 % de las ventas netas/, /condiciones acordadas individualmente que se muestran en su portal de creador prevalecen/, /momento del pago del cliente/],
      "net-sales": [/menos los reembolsos y las devoluciones de cargo/, /comisiones de procesamiento de pagos y los pagos a los asesores, no se deducen/],
      "what-earns-commission": [/compras únicas/, /suscripciones ni recargas automáticas/, /minutos gratuitos, las ofertas de bienvenida, los minutos de bonificación/],
      "pending-and-approved": [/pendiente cuando el pago del cliente se realiza correctamente/, /aprobada automáticamente 30 días después del pago/],
      clawbacks: [/deduce de su próximo pago/, /lo trasladamos/],
      "payout-schedule": [/una vez al mes, el día 1 del mes/, /\$20 para los creadores en Estados Unidos y de \$50/, /se acumula para el mes siguiente/],
      "payout-methods": [/transferencia ACH en dólares estadounidenses/, /transferencia internacional en la moneda local/, /no pagamos en dólares estadounidenses en el extranjero/],
      "bank-details": [/datos bancarios exactos y actuales/, /cifrados/],
      "disclosure": [/16 CFR Part 255/, /#publi/, /colaboración de pago/, /clara y visible/],
      "prohibited-conduct": [/menores de 18 años/, /spam/, /publicidad de pago en buscadores o redes sociales sobre el nombre o la marca de Staryield/, /cupones, ofertas, vales o cashback/, /referirse a sí mismo/, /a cambio de un registro/],
    },
  };
  it.each(locales)("%s: each clause says what the program does", (l) => {
    const doc = getLegalDocument("creator-agreement", l);
    const blocks = allBlocks(doc);
    for (const [id, facts] of Object.entries(CLAUSES[l])) {
      const start = blocks.findIndex((b) => (b.type === "h3" || b.type === "h4") && b.id === id);
      expect(start, `${l} #${id}`).toBeGreaterThan(-1);
      const end = blocks.findIndex((b, i) => i > start && (b.type === "h3" || b.type === "h4"));
      const text = blocks.slice(start + 1, end < 0 ? undefined : end).map(textOf).join("\n");
      for (const fact of facts) expect(text, `${l} #${id}`).toMatch(fact);
    }
  });

  it.each(locales)("%s: milestone table lists the three default milestones", (l) => {
    const table = section(getLegalDocument("creator-agreement", l), "milestone-bonuses").blocks.find((b) => b.type === "table");
    expect(table?.type === "table" ? table.rows.map((r) => r[0]) : []).toEqual(["$500", "$1,500", "$5,000"]);
    expect(table?.type === "table" ? table.rows.map((r) => numberTokens(r[1])[0]) : []).toEqual(["50", "150", "500"]);
  });

  it.each(locales)("%s: links the main Terms for governing law and disputes and the Privacy Policy for the data", (l) => {
    const doc = getLegalDocument("creator-agreement", l);
    const text = everything(doc);
    expect(text).toContain("(/terms#governing-law)");
    expect(text).toContain("(/terms#informal-dispute-resolution-procedures-and-arbitration)");
    expect(text).toContain("(/privacy#creator-program)");
    expect(text).toContain("Wyoming");
  });
});
