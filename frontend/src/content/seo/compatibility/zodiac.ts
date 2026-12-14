import type { Locale } from "@/i18n/config";
import type { ZodiacSign } from "@/lib/api/astrology";
import { SIGNS } from "@/lib/astro/zodiac";
import { SKY_SEO_IMAGE } from "@/lib/seo/site";
import { SEO_COMMON, SIGN_NAMES } from "@/content/seo/names";
import type { SeoPage } from "@/content/seo/types";
import { COMPATIBILITY_HUB, SIGN_CALCULATOR, compatibilityCopy, pairFacts, pairRoute, signArtwork } from "./index";
import { zodiacRoute } from "./data";

export const ZODIAC_UPDATED = "2026-12-14";

export function zodiacPage(locale: Locale, sign: ZodiacSign): SeoPage {
  const { signs, frame } = compatibilityCopy[locale];
  const { traits, brings, needs, love } = signs[sign];
  const { a: name, ofA, elementA, modalityA, rulerA } = pairFacts(locale, sign, sign);
  const wording = {
    en: {
      title: `${name} traits and compatibility`,
      intro: `Traditional astrology describes people born under ${name} as ${traits}. In a relationship, they are said to bring ${brings}.`,
      question: `What does ${name} need in a relationship?`,
      answer: `In this tradition, ${name} needs ${needs}. Ask your partner how this fits their experience.`,
      compare: `Compare ${name} with another sign`,
    },
    fr: {
      title: `${name} · Caractère et compatibilité`,
      intro: `En astrologie traditionnelle, les natifs du signe ${name} sont décrits comme ${traits}. En couple, on leur attribue ${brings}.`,
      question: `Quels sont les besoins des natifs du signe ${name} en couple ?`,
      answer: `Selon cette tradition, ils ont besoin ${needs}. Demandez à votre partenaire si cela lui correspond.`,
      compare: `Comparer le signe ${name} avec un autre signe`,
    },
    es: {
      title: `${name} · Rasgos y compatibilidad`,
      intro: `La astrología tradicional describe a ${name} como un signo ${traits}. En pareja se dice que aporta ${brings}.`,
      question: `¿Qué necesita ${name} en una relación?`,
      answer: `Según esta tradición, ${name} necesita ${needs}. Pregúntale a tu pareja si esto refleja su experiencia.`,
      compare: `Comparar ${name} con otro signo`,
    },
  }[locale];
  const route = zodiacRoute(sign);
  return {
    route, title: wording.title, h1: wording.title, description: wording.intro, intro: wording.intro,
    eyebrow: frame.eyebrow,
    artwork: [{ ...signArtwork(sign), alt: frame.signAlt(name) }],
    sections: [
      {
        id: "overview", heading: frame.headings.overview(name),
        blocks: [{ type: "facts", columns: 3, items: [
          { label: frame.labels.element(ofA), value: elementA },
          { label: frame.labels.modality(ofA), value: modalityA },
          { label: frame.labels.ruler(ofA), value: rulerA },
        ] }],
      },
      { id: "love", heading: frame.labels.love, blocks: [{ type: "p", text: love }] },
      { id: "pairings", heading: wording.compare, blocks: [{ type: "links", items: SIGNS.map((other) => ({
        href: pairRoute(sign, other), label: frame.h1(name, SIGN_NAMES[locale][other], sign === other),
      })) }] },
    ],
    faq: [{ q: wording.question, a: wording.answer }],
    related: { heading: frame.related, links: [
      { label: frame.calculatorLink, href: SIGN_CALCULATOR },
      { label: frame.hubLink, href: COMPATIBILITY_HUB },
    ] },
    breadcrumbs: [
      { name: SEO_COMMON[locale].home, route: "" },
      { name: frame.breadcrumb.hub, route: COMPATIBILITY_HUB },
      { name, route },
    ],
    image: SKY_SEO_IMAGE, imageAlt: frame.imageAlt, updated: ZODIAC_UPDATED,
  };
}
