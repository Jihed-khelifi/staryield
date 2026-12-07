import { describe, expect, it, vi } from "vitest";

vi.mock("@/lib/api/config", () => ({ API_URL: "https://api.staryield.net" }));

import { GET } from "@/app/r/[...path]/route";
import { creatorLinkTarget } from "@/lib/short-links";

const call = (path: string[]) => GET(new Request(`https://staryield.net/r/${path.join("/")}`), { params: Promise.resolve({ path }) });

describe("/r/[...path]", () => {
  it("redirects a creator slug to the API click tracker, uncached", async () => {
    const res = await call(["luna"]);
    expect(res.status).toBe(302);
    expect(res.headers.get("Location")).toBe("https://api.staryield.net/r/luna");
    expect(res.headers.get("Cache-Control")).toBe("no-store");
  });

  it("keeps the post segment", async () => {
    expect((await call(["luna", "full-moon-pull"])).headers.get("Location")).toBe("https://api.staryield.net/r/luna/full-moon-pull");
  });

  it.each([[[]], [["a", "b", "c"]], [["bad slug"]], [["../admin"]], [["x?y=1"]], [["luna", "<script>"]], [["évé"]]])("sends malformed path %j home", async (path) => {
    const res = await call(path);
    expect(res.status).toBe(302);
    expect(res.headers.get("Location")).toBe("https://staryield.net/");
  });

  it("builds targets from the configured API origin", () => {
    expect(creatorLinkTarget(["luna"], "http://localhost:3000/r/luna", "http://localhost:8080")).toBe("http://localhost:8080/r/luna");
    expect(creatorLinkTarget([], "http://localhost:3000/r", "http://localhost:8080")).toBe("http://localhost:3000/");
  });
});
