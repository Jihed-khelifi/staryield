// @vitest-environment jsdom
import { afterEach, describe, expect, it } from "vitest";
import { cleanup, screen } from "@testing-library/react";

import { tarotCard } from "@/data/tarot-deck";
import { axeViolations, renderWithI18n } from "@/test/render";
import { SPREAD_IDS, SpreadIcon } from "@/components/tarot/spread-icons";
import { TarotCard } from "@/components/tarot/tarot-card";

afterEach(cleanup);

describe("TarotCard", () => {
  it("shows the card's R2 artwork at 330 by 546 with a translated alt text", () => {
    renderWithI18n(<TarotCard card="the-star" />);
    const img = screen.getByRole("img", { name: "Tarot card: The Star" });
    expect(img.getAttribute("src")).toBe(tarotCard("the-star").image);
    expect(img.getAttribute("width")).toBe("330");
    expect(img.getAttribute("height")).toBe("546");
    expect(img.getAttribute("loading")).toBe("lazy");
  });

  it("turns a reversed card upside down and says so", () => {
    renderWithI18n(<TarotCard card="the-moon" reversed priority />);
    const img = screen.getByRole("img", { name: "Tarot card: The Moon, reversed" });
    expect(img.className).toContain("rotate-180");
    expect(img.getAttribute("loading")).toBe("eager");
  });

  it("shows the back of the deck", async () => {
    const { container } = renderWithI18n(<TarotCard card="back" />);
    expect(screen.getByRole("img", { name: "Back of a tarot card" }).getAttribute("data-card")).toBe("back");
    expect(await axeViolations(container)).toEqual([]);
  });
});

describe("SpreadIcon", () => {
  it.each(SPREAD_IDS)("draws the %s spread as an inline SVG that takes the text colour", (spread) => {
    const { container } = renderWithI18n(<SpreadIcon spread={spread} />);
    const svg = container.querySelector("svg");
    expect(svg?.getAttribute("data-spread")).toBe(spread);
    expect(svg?.getAttribute("viewBox")).toBe("0 0 160 130");
    expect(svg?.getAttribute("aria-hidden")).toBe("true");
    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelectorAll("rect").length).toBeGreaterThan(0);
  });

  it("is an image with a name when given a title, and labels the three cards in the viewer's language", () => {
    renderWithI18n(<SpreadIcon spread="three-cards" title="Three cards" />);
    expect(screen.getByRole("img", { name: "Three cards" })).toBeTruthy();
    for (const label of ["PAST", "NOW", "NEXT"]) expect(screen.getByText(label)).toBeTruthy();
  });
});
