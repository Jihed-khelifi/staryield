// @vitest-environment jsdom
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { cleanup, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type * as React from "react";

import { axeViolations, renderWithI18n } from "@/test/render";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: React.ReactNode }) => (
    <a href={href} {...rest}>
      {children}
    </a>
  ),
}));

import {
  SeoAuthorBox,
  SeoBreadcrumbs,
  SeoButton,
  SeoContentSection,
  SeoEmailCapture,
  SeoFaqBlock,
  SeoKeywordChips,
  SeoLiveReadingCta,
  SeoQuickAnswer,
  SeoReaderQuote,
  SeoRelatedCard,
  SeoTableOfContents,
  SeoToolEmbed,
} from "@/components/seo/shared";
import { topicCoverImage } from "@/data/topic-covers";

beforeAll(() => {
  // jsdom has no layout: the field scrolls itself above the phone keyboard.
  Element.prototype.scrollIntoView = vi.fn();
});
afterEach(cleanup);

describe("SEO shared components", () => {
  it("renders every component together without serious accessibility violations", async () => {
    renderWithI18n(
      <main>
        <SeoBreadcrumbs label="Breadcrumb" items={[{ label: "Home", href: "/en" }, { label: "Tarot", href: "/en/tarot" }, { label: "The Fool" }]} />
        <SeoKeywordChips label="Topics" keywords={["tarot", "love"]} />
        <SeoQuickAnswer label="QUICK ANSWER">The Fool means new beginnings.</SeoQuickAnswer>
        <SeoTableOfContents label="ON THIS PAGE" items={[{ id: "meaning", label: "Meaning" }]} />
        <SeoContentSection id="meaning" heading="Meaning">
          <p>Text</p>
        </SeoContentSection>
        <SeoReaderQuote label="FROM A READER" quote="It was spot on." author="Lena, reader" />
        <SeoToolEmbed kicker="FREE TOOL" title="Life path" description="Find yours." cta={{ label: "TRY IT", href: "/en/life-path" }} image={{ src: "/x.png", alt: "Card", width: 10, height: 10 }} />
        <SeoLiveReadingCta kicker="LIVE" title="Ask a reader" detail="first 10 minutes free" cta={{ label: "START", href: "/en/psychics" }} />
        <SeoRelatedCard href="/en/tarot/the-fool" category="TAROT" title="The Fool" excerpt="Beginnings." />
        <SeoFaqBlock kicker="FAQ" heading="Questions" items={[{ q: "What is it?", a: "A card." }]} />
        <SeoAuthorBox name="Lena R." bio="Reader." more={{ label: "More", href: "/en/authors/lena" }} />
        <SeoEmailCapture heading="Get the weekly reading" onSubscribe={async () => undefined} />
      </main>,
    );
    expect(await axeViolations()).toEqual([]);
  });

  it("shows a topic cover with its alt text in the related card", () => {
    renderWithI18n(<SeoRelatedCard href="/en/tarot" category="TAROT" title="Tarot" excerpt="Cards." image={topicCoverImage("tarot", (source) => source)} />);
    const cover = screen.getByRole("img", { name: "Three tarot cards illustration" });
    expect(cover.getAttribute("src")).toMatch(/\/assets\/v3\/topics\/tarot-[0-9a-f]{10}\.svg$/);
    expect(cover.closest("a")?.getAttribute("href")).toBe("/en/tarot");
  });

  it("marks the last breadcrumb as the current page and links the others", () => {
    renderWithI18n(<SeoBreadcrumbs label="Breadcrumb" items={[{ label: "Home", href: "/en" }, { label: "The Fool" }]} />);
    const nav = screen.getByRole("navigation", { name: "Breadcrumb" });
    expect(within(nav).getByRole("link", { name: "Home" }).getAttribute("href")).toBe("/en");
    expect(within(nav).getByText("The Fool").getAttribute("aria-current")).toBe("page");
  });

  it("emits FAQPage structured data matching the visible questions, unless turned off", () => {
    const items = [{ q: "What is it?", a: "A card." }, { q: "Why?", a: "Because." }];
    const { container, rerender } = renderWithI18n(<SeoFaqBlock kicker="FAQ" heading="Questions" items={items} />);
    const script = container.querySelector('script[type="application/ld+json"]');
    const data = JSON.parse(script?.textContent ?? "{}") as { "@type": string; mainEntity: { name: string }[] };
    expect(data["@type"]).toBe("FAQPage");
    expect(data.mainEntity.map((q) => q.name)).toEqual(["What is it?", "Why?"]);
    expect(screen.getByText("What is it?")).toBeTruthy();
    rerender(<SeoFaqBlock kicker="FAQ" heading="Questions" items={items} structuredData={false} />);
    expect(container.querySelector('script[type="application/ld+json"]')).toBeNull();
  });

  it("renders nothing for an empty FAQ", () => {
    const { container } = renderWithI18n(<SeoFaqBlock kicker="FAQ" heading="Questions" items={[]} />);
    expect(container.innerHTML).toBe("");
  });

  it("links the table of contents to section ids", () => {
    renderWithI18n(<SeoTableOfContents label="ON THIS PAGE" items={[{ id: "a", label: "Alpha" }, { id: "b", label: "Beta" }]} />);
    expect(screen.getByRole("link", { name: "Beta" }).getAttribute("href")).toBe("#b");
    expect(screen.getByRole("navigation", { name: "ON THIS PAGE" })).toBeTruthy();
  });

  it("gives the quick answer and content section their headings as labels", () => {
    renderWithI18n(
      <>
        <SeoQuickAnswer label="QUICK ANSWER">Short.</SeoQuickAnswer>
        <SeoContentSection id="s" heading="Section">
          <p>Body</p>
        </SeoContentSection>
      </>,
    );
    expect(screen.getByRole("region", { name: "QUICK ANSWER" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Section" })).toBeTruthy();
  });

  it("renders the live-reading call to action in each variant with its link", () => {
    for (const variant of ["inline", "band", "sticky"] as const) {
      const { container, unmount } = renderWithI18n(<SeoLiveReadingCta variant={variant} kicker="LIVE" title="Ask a reader" detail="free" cta={{ label: "START", href: "/en/psychics" }} />);
      expect(container.querySelector(`[data-variant="${variant}"]`)).toBeTruthy();
      expect(screen.getByRole("link", { name: "START" }).getAttribute("href")).toBe("/en/psychics");
      unmount();
    }
  });

  it("renders SeoButton as a link with an href and as a button without", () => {
    renderWithI18n(
      <>
        <SeoButton href="/en/pricing">PRICING</SeoButton>
        <SeoButton type="submit" disabled>
          SEND
        </SeoButton>
      </>,
    );
    expect(screen.getByRole("link", { name: "PRICING" }).getAttribute("href")).toBe("/en/pricing");
    expect((screen.getByRole("button", { name: "SEND" }) as HTMLButtonElement).disabled).toBe(true);
  });
});

describe("SeoEmailCapture", () => {
  it("rejects an invalid address under the field without calling the handler", async () => {
    const onSubscribe = vi.fn().mockResolvedValue(undefined);
    const u = userEvent.setup();
    renderWithI18n(<SeoEmailCapture heading="Weekly" onSubscribe={onSubscribe} />);
    const input = screen.getByLabelText("Your email");
    await u.type(input, "nope");
    await u.click(screen.getByRole("button", { name: "SUBSCRIBE" }));
    expect((await screen.findByRole("alert")).textContent).toBeTruthy();
    expect(input.getAttribute("aria-invalid")).toBe("true");
    expect(input.getAttribute("aria-describedby")).toBe(screen.getByRole("alert").id);
    expect(onSubscribe).not.toHaveBeenCalled();
  });

  it("subscribes a valid address and confirms", async () => {
    const onSubscribe = vi.fn().mockResolvedValue(undefined);
    const u = userEvent.setup();
    renderWithI18n(<SeoEmailCapture heading="Weekly" onSubscribe={onSubscribe} />);
    await u.type(screen.getByLabelText("Your email"), "lena@example.com");
    await u.click(screen.getByRole("button", { name: "SUBSCRIBE" }));
    await waitFor(() => expect(screen.getByTestId("email-capture-done")).toBeTruthy());
    expect(onSubscribe).toHaveBeenCalledWith("lena@example.com");
  });

  it("keeps the address and shows a retryable error when subscribing fails", async () => {
    const onSubscribe = vi.fn().mockRejectedValueOnce(new Error("down")).mockResolvedValueOnce(undefined);
    const u = userEvent.setup();
    renderWithI18n(<SeoEmailCapture heading="Weekly" onSubscribe={onSubscribe} />);
    const input = screen.getByLabelText("Your email") as HTMLInputElement;
    await u.type(input, "lena@example.com");
    await u.click(screen.getByRole("button", { name: "SUBSCRIBE" }));
    expect((await screen.findByRole("alert")).textContent).toContain("could not subscribe");
    expect(input.value).toBe("lena@example.com");
    await u.click(screen.getByRole("button", { name: "SUBSCRIBE" }));
    await waitFor(() => expect(screen.getByTestId("email-capture-done")).toBeTruthy());
    expect(onSubscribe).toHaveBeenCalledTimes(2);
  });
});
