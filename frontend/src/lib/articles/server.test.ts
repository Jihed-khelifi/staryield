import { afterEach, describe, it, expect, vi } from "vitest";
import { fetchArticle, fetchArticlePage } from "./server";

afterEach(() => vi.unstubAllGlobals());
describe("article responses", () => {
  it("preserves a missing article but reports transport and malformed data failures", async () => {
    const fetch = vi
      .fn()
      .mockResolvedValueOnce(new Response(null, { status: 404 }))
      .mockResolvedValueOnce(new Response(null, { status: 503 }))
      .mockResolvedValueOnce(Response.json({ title: "missing fields" }));
    vi.stubGlobal("fetch", fetch);
    expect(await fetchArticle("en", "../admin")).toBeNull();
    expect(fetch).not.toHaveBeenCalled();
    expect(await fetchArticle("en", "deleted")).toBeNull();
    await expect(fetchArticle("fr", "missing")).rejects.toThrow("unavailable");
    await expect(fetchArticle("en", "malformed")).rejects.toThrow("Invalid");
  });
  it("prevents a malformed page from creating unsafe links or a cursor loop", async () => {
    const cursor = "2ab99b51-7ff0-4e54-a18b-482919dc8406";
    vi.stubGlobal(
      "fetch",
      vi
        .fn()
        .mockResolvedValueOnce(Response.json({ items: [{ slug: "/unsafe" }] }))
        .mockResolvedValueOnce(Response.json({ items: [], next_cursor: cursor })),
    );
    await expect(fetchArticlePage("fr")).rejects.toThrow("Invalid");
    await expect(fetchArticlePage("es", cursor)).rejects.toThrow("cursor");
  });
});

it("encodes literal searches and rejects untrusted covers", async () => {
  const fetch = vi.fn().mockResolvedValueOnce(Response.json({ items: [] })).mockResolvedValueOnce(Response.json({
    items: [{ slug: "moon", title: "Moon", summary: "Intro", updated_at: "2026-12-12", cover_url: "https://untrusted.test/cover.jpg", cover_alt: "Moon" }],
  }));
  vi.stubGlobal("fetch", fetch);
  await fetchArticlePage("fr", undefined, 10, { q: "a&b", category: "moon" });
  const params = new URL(fetch.mock.calls[0][0]).searchParams;
  expect(params.get("q")).toBe("a&b");
  expect(params.get("category")).toBe("moon");
  await expect(fetchArticlePage("en")).rejects.toThrow("Invalid");
});
