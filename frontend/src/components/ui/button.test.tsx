// @vitest-environment jsdom
import Link from "next/link";
import { afterEach, describe, expect, it } from "vitest";
import { cleanup, render, screen } from "@testing-library/react";

import { Button } from "@/components/ui/button";

afterEach(cleanup);

describe("Version 3 Button set", () => {
  it.each([
    ["l", "h-[52px]", "px-8"],
    ["m", "h-11", "px-6"],
    ["s", "h-9", "px-4"],
  ] as const)("primary %s is %s high with the amber paper style", (size, height, padding) => {
    render(<Button variant="primary" size={size}>Label</Button>);
    const button = screen.getByRole("button", { name: "Label" });
    expect(button.className).toContain(height);
    expect(button.className).toContain(padding);
    expect(button.className).toContain("paper-overlay");
    expect(button.className).toContain("bg-theme-amber");
    expect(button.className).toContain("text-theme-on-accent");
    expect(button.className).toContain("hover:bg-theme-accent-hover");
  });

  it("outlined has an ink outline that fills softly on hover", () => {
    render(<Button variant="outlined" size="m">Label</Button>);
    const button = screen.getByRole("button", { name: "Label" });
    expect(button.className).toContain("border-theme-text");
    expect(button.className).toContain("hover:bg-theme-accent-soft");
  });

  it("text is an underlined link-like button without padding, larger per size", () => {
    render(<Button variant="text" size="l">Label</Button>);
    const button = screen.getByRole("button", { name: "Label" });
    expect(button.className).toContain("underline");
    expect(button.className).toContain("px-0");
    expect(button.className).toContain("text-base");
  });

  it("renders as a link with asChild and keeps its disabled state", () => {
    render(
      <>
        <Button asChild variant="primary" size="s">
          <Link href="/x">Go</Link>
        </Button>
        <Button variant="primary" disabled>Off</Button>
      </>,
    );
    expect(screen.getByRole("link", { name: "Go" }).getAttribute("data-variant")).toBe("primary");
    expect((screen.getByRole("button", { name: "Off" }) as HTMLButtonElement).disabled).toBe(true);
  });
});
