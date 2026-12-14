import { match } from "@formatjs/intl-localematcher"
import Negotiator from "negotiator"
import { NextResponse, type NextRequest } from "next/server"

import { defaultLocale, locales } from "@/i18n/config"
import { isRefundAlias } from "@/lib/legal/refund-aliases" // revisions 5.1
import { parseLifePathSlug } from "@/content/seo/life-path/data"
import { canonicalPairPath } from "@/content/seo/compatibility/data" // growth: seo

const LOCALE_COOKIE = "STARYIELD_LOCALE"

function getLocale(request: NextRequest) {
  const cookieLocale = request.cookies.get(LOCALE_COOKIE)?.value
  if (cookieLocale && (locales as readonly string[]).includes(cookieLocale)) {
    return cookieLocale
  }

  const acceptLanguage = request.headers.get("accept-language")
  if (!acceptLanguage) return defaultLocale

  const languages = new Negotiator({
    headers: { "accept-language": acceptLanguage },
  }).languages()

  try {
    return match(languages, locales as readonly string[], defaultLocale)
  } catch {
    return defaultLocale
  }
}

export function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl

  // revisions 5.1: /refunds, /refund, /reimburse and /refunds-policy (with or without a locale)
  // go permanently (308) to /{locale}/refund-policy, in one hop (docs/platform-extensions.md §25.6).
  const segments = pathname.split("/").filter(Boolean)
  const explicit = segments.length === 2 && (locales as readonly string[]).includes(segments[0]) ? segments[0] : null
  if ((segments.length === 1 && isRefundAlias(segments[0])) || (explicit && isRefundAlias(segments[1]))) {
    const target = request.nextUrl.clone()
    target.pathname = `/${explicit ?? getLocale(request)}/refund-policy`
    return NextResponse.redirect(target, 308)
  }

  // Keep the published life-path canonicals, including when following a short link.
  const prefix = locales.find((lang) => segments[0] === lang)
  const [family, slug, extra] = prefix ? segments.slice(1) : segments
  if (family === "numerology" && slug?.startsWith("life-path-") && !extra) {
    const key = slug.slice("life-path-".length)
    if (key === "calculator" || parseLifePathSlug(key) !== null) {
      const route = key === "calculator" ? "calculators/path-of-life" : `life-path-number/${key}`
      const target = request.nextUrl.clone()
      target.pathname = `/${prefix ?? getLocale(request)}/${route}`
      return NextResponse.redirect(target, 308)
    }
  }

  // growth (seo): a reversed sign pairing (/compatibility/leo-and-aries, with or without a locale)
  // goes permanently (308) to its canonical page (/{locale}/compatibility/aries-and-leo), in one hop.
  const pair = canonicalPairPath(pathname)
  if (pair) {
    const target = request.nextUrl.clone()
    target.pathname = pair.startsWith("/compatibility/") ? `/${getLocale(request)}${pair}` : pair
    return NextResponse.redirect(target, 308)
  }

  const pathnameHasLocale = locales.some(
    (locale) => pathname === `/${locale}` || pathname.startsWith(`/${locale}/`)
  )

  if (pathnameHasLocale) return

  const locale = getLocale(request)
  request.nextUrl.pathname = `/${locale}${pathname}`

  return NextResponse.redirect(request.nextUrl)
}

export const config = {
  // `/go/:code` short links and `/r/:slug/:post` creator links are route handlers outside the locale tree.
  matcher: ["/((?!_next|api|assets|go/|r/|favicon.ico|.*\\.[\\w]+$).*)"],
}
