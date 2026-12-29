import { SeverityNumber, type LogAttributes } from "@opentelemetry/api-logs"
import { OTLPLogExporter } from "@opentelemetry/exporter-logs-otlp-http"
import { resourceFromAttributes } from "@opentelemetry/resources"
import { BatchLogRecordProcessor, LoggerProvider } from "@opentelemetry/sdk-logs"
import { after } from "next/server"

/**
 * Sends one INFO line to PostHog Logs after the response. Only lines passed here are exported: the app's own
 * logger and console output are not. Never put paths, codes, tokens or user data in `body` or `attributes`.
 */
export function logToPostHog(body: string, attributes: LogAttributes = {}): void {
  const token = process.env.NEXT_PUBLIC_POSTHOG_PROJECT_TOKEN?.trim()
  const host = process.env.NEXT_PUBLIC_POSTHOG_HOST?.trim()

  if (!token || !host) {
    if (process.env.NODE_ENV !== "production") {
      const missing = token ? "NEXT_PUBLIC_POSTHOG_HOST" : "NEXT_PUBLIC_POSTHOG_PROJECT_TOKEN"
      console.warn(`${missing} variable required by PostHog is missing or un-configured, this causes events to be silently missed. This error stops appearing once ${missing} is configured`)
    }
    return
  }

  try {
    after(async () => {
      // A provider per request: a Worker must not share pending I/O between requests.
      const provider = new LoggerProvider({
        resource: resourceFromAttributes({ "service.name": "staryield-web" }),
        processors: [
          new BatchLogRecordProcessor({
            exporter: new OTLPLogExporter({
              url: `${host.replace(/\/+$/, "")}/i/v1/logs`,
              headers: { Authorization: `Bearer ${token}`, "Content-Type": "application/json" },
              timeoutMillis: 2000,
            }),
          }),
        ],
      })
      provider.getLogger("staryield-web").emit({ body, severityNumber: SeverityNumber.INFO, severityText: "INFO", attributes })
      // shutdown() flushes; a slow or unreachable PostHog must not surface anywhere.
      await provider.shutdown().catch(() => {})
    })
  } catch {
    // after() throws outside a request (unit tests): logging never affects the caller.
  }
}
