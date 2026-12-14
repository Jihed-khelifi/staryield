// @vitest-environment jsdom
import { cleanup, fireEvent, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { CompatibilityTab } from "@/components/account/compatibility-tab";
import { ApiError } from "@/lib/api/errors";
import { renderWithI18n } from "@/test/render";

afterEach(cleanup);

describe("CompatibilityTab", () => {
  it("lets a user on a cusp choose either sign and ignores unknown or duplicate options", () => {
    const data = { sign: "pisces", sun_sign_uncertain: true, sun_sign_alternatives: ["Pisces", "aries", "unknown"] };
    renderWithI18n(<CompatibilityTab horoscope={{ data, loading: false, error: null, reload: vi.fn() }} />);
    const signs = within(screen.getByTestId("compatibility-signs"));
    expect(signs.getAllByRole("link")).toHaveLength(12);
    expect(screen.getAllByRole("button")).toHaveLength(2);
    const other = signs.getByRole("link", { name: "Leo" });
    expect(other.getAttribute("href")).toContain("pisces");
    fireEvent.click(screen.getByRole("button", { name: "Aries" }));
    expect(other.getAttribute("href")).toContain("aries");
    expect(other.getAttribute("href")).not.toContain("pisces");
  });

  it("offers account settings when the saved birth date is missing", () => {
    const error = new ApiError({ code: "validation_failed", message: "missing date", details: { fields: { birth_date: "required" } } });
    renderWithI18n(<CompatibilityTab horoscope={{ data: null, loading: false, error, reload: vi.fn() }} />);
    expect(screen.getByRole("link", { name: "Open settings" }).getAttribute("href")).toBe("/en/profile/settings");
  });

  it("allows retry after a temporary failure", () => {
    const reload = vi.fn();
    const error = new ApiError({ code: "service_unavailable", message: "down", status: 503 });
    renderWithI18n(<CompatibilityTab horoscope={{ data: null, loading: false, error, reload }} />);
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(reload).toHaveBeenCalledOnce();
  });
});
