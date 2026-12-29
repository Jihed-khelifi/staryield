/**
 * Creator links: `https://staryield.net/r/:slug[/:post]` → `${API}/r/:slug[/:post]` (docs/creator-program.md §6).
 * The API records the click, sets the attribution cookie for human clicks and redirects to the destination with
 * `sy_click`; unknown links are sent home by the API. Malformed paths never leave the site.
 *
 * Excluded from the locale proxy (src/proxy.ts) so the path is not prefixed.
 */
import { logToPostHog } from "@/lib/posthog-logs";
import { creatorLinkTarget } from "@/lib/short-links";

export async function GET(request: Request, ctx: { params: Promise<{ path: string[] }> }) {
  const { path } = await ctx.params;
  logToPostHog("creator link redirect served", { route: "/r/[...path]" });
  return new Response(null, {
    status: 302,
    headers: {
      Location: creatorLinkTarget(path, request.url),
      // Every visit must reach the API so clicks are counted.
      "Cache-Control": "no-store",
    },
  });
}
