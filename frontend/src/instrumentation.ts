import type { Instrumentation } from "next";

import { getPostHogClient } from "@/lib/posthog-server";

/** Server errors no route handled (render, route handler, server action, proxy) go to PostHog. */
export const onRequestError: Instrumentation.onRequestError = async (error, request, context) => {
  const client = getPostHogClient();
  if (!client) return;

  // The route pattern, never the request path or headers: those can carry tokens.
  client.captureException(error, {
    properties: { method: request.method, route: context.routePath, route_type: context.routeType },
  });
  await client.shutdown(2000).catch(() => {});
};
