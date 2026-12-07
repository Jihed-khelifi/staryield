// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

import { axeViolations, renderWithI18n } from "@/test/render";

const m = vi.hoisted(() => ({ track: vi.fn() }));
vi.mock("@/lib/analytics", () => ({ track: m.track }));

import en from "@/i18n/dictionaries/copy-en.json";
import { createTranslateCopy } from "@/i18n/translate-copy";
import { ShareStoryCard } from "@/components/share/share-story";
import { lifePathStory } from "@/lib/share/story-spec";

const story = lifePathStory({ number: 7, title: "the seeker", personalYear: 3, personalMonth: 9, keywords: ["quiet mind"] }, createTranslateCopy(en));
const PNG = new Blob(["png"], { type: "image/png" });

function setShare(share: (data: ShareData) => Promise<void>, canShare = true) {
  Object.defineProperty(navigator, "share", { configurable: true, value: vi.fn(share) });
  Object.defineProperty(navigator, "canShare", { configurable: true, value: vi.fn(() => canShare) });
  return navigator.share as unknown as ReturnType<typeof vi.fn>;
}

let clicked: { download: string }[] = [];
beforeEach(() => {
  m.track.mockReset();
  clicked = [];
  URL.createObjectURL = vi.fn(() => "blob:story");
  URL.revokeObjectURL = vi.fn();
  vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (this: HTMLAnchorElement) {
    clicked.push({ download: this.download });
  });
  window.history.replaceState(null, "", "/en");
});
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  Reflect.deleteProperty(navigator, "share");
  Reflect.deleteProperty(navigator, "canShare");
  Reflect.deleteProperty(navigator, "clipboard");
});

async function ready(render = vi.fn().mockResolvedValue(PNG)) {
  renderWithI18n(<ShareStoryCard story={story} render={render} />);
  await screen.findByTestId("share-story-preview");
  return render;
}

describe("ShareStoryCard", () => {
  it("shows a loading state, then the 9:16 preview with its alt text, and passes axe", async () => {
    renderWithI18n(<ShareStoryCard story={story} render={vi.fn().mockResolvedValue(PNG)} />);
    expect(screen.getByTestId("share-story-loading")).toBeTruthy();
    expect((screen.getByTestId("share-story-save") as HTMLButtonElement).disabled).toBe(true);
    const preview = await screen.findByTestId("share-story-preview");
    expect(preview.getAttribute("alt")).toBe(story.alt);
    expect(preview.getAttribute("width")).toBe("1080");
    expect(await axeViolations()).toEqual([]);
  });

  it("saves the image under the story's file name and announces it", async () => {
    await ready();
    await userEvent.click(screen.getByTestId("share-story-save"));
    expect(clicked).toHaveLength(1);
    expect(clicked[0].download).toMatch(/\.png$/);
    expect(screen.getByTestId("share-story-feedback").textContent).toContain("Image saved");
    expect(m.track).toHaveBeenCalledWith("share_completed", { kind: "life-path", method: "download" });
  });

  it("shares the PNG through the share sheet when the browser can share files", async () => {
    const share = setShare(async () => undefined);
    await ready();
    await userEvent.click(screen.getByTestId("share-story-instagram"));
    await waitFor(() => expect(share).toHaveBeenCalledTimes(1));
    const data = share.mock.calls[0][0] as ShareData;
    expect(data.files).toHaveLength(1);
    expect(data.files?.[0].type).toBe("image/png");
    expect(data.text).toBe(story.shareText);
    expect(data.url).toContain("/en/life-path");
    await waitFor(() => expect(screen.getByTestId("share-story-feedback").textContent).toContain("Shared"));
    expect(m.track).toHaveBeenCalledWith("share_completed", { kind: "life-path", method: "native" });
  });

  it("falls back to saving the image, with instructions, when files cannot be shared", async () => {
    setShare(async () => undefined, false);
    await ready();
    await userEvent.click(screen.getByTestId("share-story-instagram"));
    expect(clicked).toHaveLength(1);
    expect(screen.getByTestId("share-story-feedback").textContent).toContain("Open Instagram");
  });

  it("treats a dismissed share sheet as neither success nor error", async () => {
    const share = setShare(() => Promise.reject(new DOMException("cancelled", "AbortError")));
    await ready();
    await userEvent.click(screen.getByTestId("share-story-instagram"));
    await waitFor(() => expect(share).toHaveBeenCalled());
    expect(screen.getByTestId("share-story-feedback").textContent).toBe("");
    expect(m.track).not.toHaveBeenCalled();
    expect((screen.getByTestId("share-story-instagram") as HTMLButtonElement).disabled).toBe(false);
  });

  it("explains a failed share and points to the alternatives", async () => {
    setShare(() => Promise.reject(new Error("boom")));
    await ready();
    await userEvent.click(screen.getByTestId("share-story-instagram"));
    await waitFor(() => expect(screen.getByTestId("share-story-feedback").textContent).toContain("Sharing did not work"));
  });

  it("copies the link, or shows it to copy by hand when the clipboard is refused", async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, "clipboard", { configurable: true, value: { writeText } });
    await ready();
    await userEvent.click(screen.getByTestId("share-story-copy"));
    expect(writeText).toHaveBeenCalledWith(expect.stringContaining("/en/life-path"));
    expect(screen.getByTestId("share-story-feedback").textContent).toContain("Link copied");

    writeText.mockRejectedValue(new Error("denied"));
    await userEvent.click(screen.getByTestId("share-story-copy"));
    await waitFor(() => expect((screen.getByTestId("share-story-link") as HTMLInputElement).value).toContain("/en/life-path"));
    expect(screen.getByTestId("share-story-feedback").textContent).toContain("Copy the link below");
  });

  it("uses the given url instead of the story page", async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, "clipboard", { configurable: true, value: { writeText } });
    renderWithI18n(<ShareStoryCard story={story} url="https://staryield.net/en/x" render={vi.fn().mockResolvedValue(PNG)} />);
    await screen.findByTestId("share-story-preview");
    await userEvent.click(screen.getByTestId("share-story-copy"));
    expect(writeText).toHaveBeenCalledWith("https://staryield.net/en/x");
  });

  it("shows an alert with a retry when the image cannot be drawn, then recovers", async () => {
    const render = vi.fn().mockRejectedValueOnce(new Error("no canvas")).mockResolvedValue(PNG);
    renderWithI18n(<ShareStoryCard story={story} render={render} />);
    expect((await screen.findByRole("alert")).textContent).toContain("could not create your image");
    expect((screen.getByTestId("share-story-save") as HTMLButtonElement).disabled).toBe(true);
    await userEvent.click(screen.getByTestId("share-story-retry"));
    await screen.findByTestId("share-story-preview");
    expect(render).toHaveBeenCalledTimes(2);
  });

  it("releases the object URL when it goes away", async () => {
    renderWithI18n(<ShareStoryCard story={story} render={vi.fn().mockResolvedValue(PNG)} />);
    await screen.findByTestId("share-story-preview");
    cleanup();
    expect(URL.revokeObjectURL).toHaveBeenCalledWith("blob:story");
  });
});
