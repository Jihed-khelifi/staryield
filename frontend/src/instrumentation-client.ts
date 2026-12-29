import posthog from "posthog-js"

import { analyticsOptedOut } from "@/lib/analytics"

const token = process.env.NEXT_PUBLIC_POSTHOG_PROJECT_TOKEN?.trim()
const host = process.env.NEXT_PUBLIC_POSTHOG_HOST?.trim()

/** URL fragments carry secrets and birth data here, and some links a `?token=`: never send either. */
function scrubUrls(properties: Record<string, unknown> = {}) {
  for (const [key, value] of Object.entries(properties)) {
    if (typeof value === "string" && /^https?:/.test(value)) {
      properties[key] = value.replace(/#.*$/, "").replace(/([?&]token=)[^&]*/g, "$1redacted")
    }
  }
}

if (!token || !host) {
  if (process.env.NODE_ENV === "development") {
    const missing = token ? "NEXT_PUBLIC_POSTHOG_HOST" : "NEXT_PUBLIC_POSTHOG_PROJECT_TOKEN"
    console.error(`${missing} variable required by PostHog is missing or un-configured, this causes events to be silently missed. This error stops appearing once ${missing} is configured`)
  }
} else if (!analyticsOptedOut()) {
  posthog.init(token, {
    api_host: host,
    // The host is our proxy; links into PostHog (toolbar, replays) still need the app's own address.
    ui_host: "https://us.posthog.com",
    defaults: "2026-08-30",
    capture_exceptions: true,
    // Honour a refusal saved in Settings after the page loaded.
    before_send: (event) => {
      if (!event || analyticsOptedOut()) return null
      scrubUrls(event.properties)
      scrubUrls(event.$set)
      scrubUrls(event.$set_once)
      return event
    },
  })
}
