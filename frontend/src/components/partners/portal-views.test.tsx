// @vitest-environment jsdom
import * as React from "react";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";

import { ApiError } from "@/lib/api/errors";
import type { PortalLedgerLine } from "@/lib/api/creators";
import { ToastProvider } from "@/components/feedback/toast-provider";
import { dashboardFixture } from "@/test/creator-fixtures";
import { axeViolations, renderWithI18n as baseRender, stubResizeObserver } from "@/test/render";

const renderWithI18n = (ui: React.ReactElement) => baseRender(<ToastProvider>{ui}</ToastProvider>);

const mocks = vi.hoisted(() => ({
  api: { dashboard: vi.fn(), bookingOptions: vi.fn(), ledger: vi.fn(), bindCode: vi.fn() },
  reload: vi.fn(),
}));
vi.mock("@/lib/api/creators", async (importActual) => ({ ...(await importActual<typeof import("@/lib/api/creators")>()), creatorsApi: mocks.api }));
vi.mock("@/lib/auth/session-provider", () => ({
  useRealtimeEvent: () => undefined,
  useSession: () => ({ reload: mocks.reload, user: { role: "client" } }),
}));

import { PartnerBadge, PartnerMinutesBanner } from "@/components/chat/partner-badge";
import { CreatorCodeBox } from "@/components/billing/top-up/creator-code-box";
import { CreatorCodeDisclosure } from "@/components/creators/creator-code-field";
import { BookingForm } from "@/components/partners/book/booking-form";
import { PartnerDashboard } from "@/components/partners/dashboard/dashboard";
import { EarningsPage } from "@/components/partners/earnings/earnings-page";
import { CreatorPortalProvider, useCreatorPortal } from "@/lib/creators/portal-provider";

/** Like the shell: children render once the dashboard is loaded. */
function Loaded({ children }: { children: React.ReactNode }) {
  const { dashboard } = useCreatorPortal();
  return dashboard ? <>{children}</> : null;
}

beforeAll(stubResizeObserver);
beforeEach(() => {
  for (const fn of Object.values(mocks.api)) fn.mockReset();
  mocks.reload.mockReset();
  mocks.api.dashboard.mockResolvedValue(dashboardFixture());
  mocks.api.bookingOptions.mockResolvedValue({ advisors: [], days: [], durations: [10], minutes_left: 10, timezone: "Europe/Rome" });
});
afterEach(cleanup);

const line = (n: number, over: Partial<PortalLedgerLine> = {}): PortalLedgerLine => ({
  id: `l${n}`,
  date: "2026-12-01T10:00:00Z",
  type: "commission",
  status: "approved",
  product: "starter pack",
  paid_by_customer_cents: 2500,
  amount_cents: 500,
  ...over,
});

describe("PartnerDashboard", () => {
  it("renders the welcome, link and code, funnel, earnings, milestone and credits", async () => {
    renderWithI18n(<CreatorPortalProvider><Loaded><PartnerDashboard /></Loaded></CreatorPortalProvider>);
    expect(await screen.findByText("Hi Luna")).toBeTruthy();
    expect(screen.getByTestId("founding-badge")).toBeTruthy();
    expect(screen.getAllByText("staryield.net/r/luna").length).toBeGreaterThan(0);
    expect(screen.getByText(/Your funnel/)).toBeTruthy();
    expect(screen.getByText("Next bonus")).toBeTruthy();
    expect(screen.getByText("Reading credits")).toBeTruthy();
    // The tax form is missing: the banner asks for the required form.
    expect(screen.getByText(/upload my W-8BEN/i)).toBeTruthy();
  });

  it("asks for the dashboard of another range when a tab is chosen", async () => {
    renderWithI18n(<CreatorPortalProvider><Loaded><PartnerDashboard /></Loaded></CreatorPortalProvider>);
    await screen.findByText("Hi Luna");
    fireEvent.click(within(screen.getByTestId("range-tabs")).getByRole("button", { name: "7 days" }));
    await waitFor(() => expect(mocks.api.dashboard.mock.calls.at(-1)?.[0]).toBe("7d"));
  });

  it("has no serious accessibility violations", async () => {
    const { container } = renderWithI18n(<CreatorPortalProvider><Loaded><PartnerDashboard /></Loaded></CreatorPortalProvider>);
    await screen.findByText("Hi Luna");
    expect(await axeViolations(container)).toEqual([]);
  });
});

describe("EarningsPage", () => {
  const renderPage = () => renderWithI18n(<CreatorPortalProvider><Loaded><EarningsPage /></Loaded></CreatorPortalProvider>);

  it("loads more lines under the first page and filters by type", async () => {
    mocks.api.ledger
      .mockResolvedValueOnce({ items: [line(1), line(2)], next_cursor: "c2" })
      .mockResolvedValueOnce({ items: [line(3)] })
      .mockResolvedValue({ items: [line(9, { type: "bonus", product: "milestone: $500 in sales" })] });
    renderPage();
    await waitFor(() => expect(screen.getByTestId("ledger")).toBeTruthy());
    await waitFor(() => expect(within(screen.getByTestId("ledger")).getAllByText(/starter pack|a referral/i).length).toBeGreaterThan(0));
    fireEvent.click(await screen.findByTestId("ledger-more"));
    await waitFor(() => expect(mocks.api.ledger.mock.calls[1][0]).toMatchObject({ cursor: "c2" }));
    await waitFor(() => expect(screen.getByTestId("ledger-count").textContent).toContain("3"));
    expect(screen.queryByTestId("ledger-more")).toBeNull();
    fireEvent.click(screen.getByTestId("ledger-filter-bonus"));
    await waitFor(() => expect(mocks.api.ledger.mock.calls.at(-1)?.[0]).toMatchObject({ type: "bonus" }));
  });

  it("shows the empty state", async () => {
    mocks.api.ledger.mockResolvedValue({ items: [] });
    renderPage();
    expect(await screen.findByTestId("ledger-empty")).toBeTruthy();
  });

  it("shows an error with retry", async () => {
    mocks.api.ledger.mockRejectedValueOnce(new ApiError({ status: 500, code: "internal", message: "x" })).mockResolvedValue({ items: [line(1)] });
    renderPage();
    const retry = await screen.findByRole("button", { name: /try again|retry/i });
    fireEvent.click(retry);
    await waitFor(() => expect(mocks.api.ledger).toHaveBeenCalledTimes(2));
  });
});

describe("creator code", () => {
  it("stays collapsed until opened, validates the format and reports changes", () => {
    const onChange = vi.fn();
    renderWithI18n(<CreatorCodeDisclosure value="" onChange={onChange} />);
    const toggle = screen.getByTestId("creator-code-toggle");
    expect(toggle.getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(toggle);
    const input = screen.getByTestId("creator-code-input");
    fireEvent.change(input, { target: { value: "ab" } });
    expect(onChange).toHaveBeenCalledWith("AB");
  });

  it("opens by itself and shows the format message for a prefilled bad code", () => {
    renderWithI18n(<CreatorCodeDisclosure value="x" onChange={vi.fn()} forceError />);
    expect(screen.getByTestId("creator-code-message").textContent).toBe("A creator code has 3 to 32 letters, digits, dashes or underscores.");
  });

  it("applies a code at checkout and shows the bonus minutes", async () => {
    mocks.api.bindCode.mockResolvedValue({ bound: true, bonus_minutes: 5 });
    renderWithI18n(<CreatorCodeBox />);
    fireEvent.click(screen.getByTestId("checkout-creator-code-field-toggle"));
    fireEvent.change(screen.getByTestId("checkout-creator-code-field-input"), { target: { value: "luna" } });
    fireEvent.click(screen.getByTestId("creator-code-apply"));
    expect((await screen.findByTestId("creator-code-success")).textContent).toContain("5 free minutes");
    expect(mocks.api.bindCode).toHaveBeenCalledWith("LUNA");
    expect(mocks.reload).toHaveBeenCalled();
  });

  it("maps an unknown code onto the field", async () => {
    mocks.api.bindCode.mockRejectedValue(new ApiError({ status: 404, code: "creator_code_unknown", message: "no" }));
    renderWithI18n(<CreatorCodeBox />);
    fireEvent.click(screen.getByTestId("checkout-creator-code-field-toggle"));
    fireEvent.change(screen.getByTestId("checkout-creator-code-field-input"), { target: { value: "nope" } });
    fireEvent.click(screen.getByTestId("creator-code-apply"));
    await waitFor(() => expect(screen.getByTestId("checkout-creator-code-field-message").textContent).not.toBe(""));
    expect(screen.queryByTestId("creator-code-success")).toBeNull();
  });
});

describe("advisor side", () => {
  it("shows the partner badge", () => {
    renderWithI18n(<PartnerBadge />);
    expect(screen.getByTestId("partner-badge").textContent).toBe("Partner creator");
  });

  it("shows the minutes banner only for partner readings", () => {
    const { rerender } = renderWithI18n(<PartnerMinutesBanner partner={undefined} />);
    expect(screen.queryByTestId("partner-minutes-banner")).toBeNull();
    rerender(<PartnerMinutesBanner partner={{ minutes_left: 8, minutes_total: 15, booking_id: "b1" }} />);
    expect(screen.getByTestId("partner-minutes-banner").textContent).toBe("Partner reading: 8 of 15 minutes left.");
  });
});

describe("partner booking availability", () => {
  const early = "2027-01-11T12:00:00Z";
  const late = "2027-01-11T12:30:00Z";
  const reader = { id: "a", name: "Alba", slug: "alba", image_url: "", skills: [], headline: "" };
  const options = {
    advisors: [{ ...reader, max_minutes: { [early]: 30, [late]: 0 } }, { ...reader, id: "b", slug: "luna", name: "Luna" }],
    days: [{ date: "2027-01-11", slots: [early, late] }],
    durations: [15, 30, 45, 60],
    timezone: "Europe/Rome" as const,
    minutes_left: 60,
  };
  it("filters starts and durations by reader and requires a new time on switch", () => {
    renderWithI18n(<BookingForm options={options} onConflict={vi.fn()} onBooked={vi.fn()} />);
    expect(screen.queryByTestId(`slot-${late}`)).toBeNull();
    fireEvent.click(screen.getByTestId(`slot-${early}`));
    expect(screen.queryByTestId("duration-45")).toBeNull();
    expect(screen.getByTestId("booking-confirm").hasAttribute("disabled")).toBe(false);
    fireEvent.click(screen.getByTestId("reader-luna"));
    expect(screen.getByTestId("booking-confirm").hasAttribute("disabled")).toBe(true);
    fireEvent.click(screen.getByTestId(`slot-${late}`));
    expect(screen.getByTestId("duration-60")).toBeTruthy();
  });
  it("prevents submitting a choice removed in a fresh snapshot", () => {
    const props = { initialAdvisorId: "b", onBooked: vi.fn(), onConflict: vi.fn() };
    const { rerender } = baseRender(<BookingForm options={options} {...props} />);
    fireEvent.click(screen.getByTestId(`slot-${late}`));
    fireEvent.click(screen.getByTestId("duration-60"));
    rerender(<BookingForm options={{ ...options, minutes_left: 30 }} {...props} />);
    expect(screen.getByTestId("booking-confirm").hasAttribute("disabled")).toBe(true);
    fireEvent.click(screen.getByTestId("duration-30"));
    expect(screen.getByTestId("booking-confirm").hasAttribute("disabled")).toBe(false);
    rerender(<BookingForm options={{ ...options, days: [] }} {...props} />);
    expect(screen.getByTestId("booking-confirm").hasAttribute("disabled")).toBe(true);
    expect(screen.queryByTestId("booking-summary")).toBeNull();
  });
});
