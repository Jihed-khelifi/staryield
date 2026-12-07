// @vitest-environment jsdom
import * as React from "react";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import { act, cleanup, fireEvent, screen, waitFor } from "@testing-library/react";

import { ApiError } from "@/lib/api/errors";
import { dashboardFixture } from "@/test/creator-fixtures";
import { ToastProvider } from "@/components/feedback/toast-provider";
import { renderWithI18n as baseRender, stubResizeObserver } from "@/test/render";

const renderWithI18n = (ui: React.ReactElement) => baseRender(<ToastProvider>{ui}</ToastProvider>);

const mocks = vi.hoisted(() => ({
  api: {
    dashboard: vi.fn(),
    createLink: vi.fn(),
    uploadTaxForm: vi.fn(),
    payoutAccount: vi.fn(),
    savePayoutAccount: vi.fn(),
  },
  handlers: new Set<(event: unknown) => void>(),
}));
vi.mock("@/lib/api/creators", async (importActual) => ({ ...(await importActual<typeof import("@/lib/api/creators")>()), creatorsApi: mocks.api }));
vi.mock("@/lib/auth/session-provider", () => ({
  useSession: () => ({ user: { id: "u1", email: "luna@example.com", role: "client" } }),
  useRealtimeEvent: (_name: string, handler: (event: unknown) => void) => {
    React.useEffect(() => {
      mocks.handlers.add(handler);
      return () => void mocks.handlers.delete(handler);
    }, [handler]);
  },
}));

import { LinkBuilder } from "@/components/partners/links/link-builder";
import { BankDetailsCard } from "@/components/partners/payouts/bank-details-card";
import { TaxFormCard } from "@/components/partners/payouts/tax-form-card";
import { NotPartnerState } from "@/components/partners/portal-shell";
import { CreatorPortalProvider, PORTAL_REFRESH_DEBOUNCE_MS, useCreatorPortal, useCreatorUpdates } from "@/lib/creators/portal-provider";

beforeAll(stubResizeObserver);
beforeEach(() => {
  Element.prototype.scrollIntoView = vi.fn();
  for (const fn of Object.values(mocks.api)) fn.mockReset();
  mocks.handlers.clear();
  mocks.api.dashboard.mockResolvedValue(dashboardFixture());
});
afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

const emit = (reason: string) => act(() => mocks.handlers.forEach((h) => h({ reason })));

function Probe({ onTax }: { onTax?: () => void }) {
  const { dashboard, range, setRange, error } = useCreatorPortal();
  useCreatorUpdates(["tax"], onTax ?? (() => undefined));
  return (
    <div>
      <p data-testid="name">{dashboard?.creator.first_name ?? "none"}</p>
      <p data-testid="range">{range}</p>
      <p data-testid="error">{error?.code ?? ""}</p>
      <button onClick={() => setRange("7d")}>seven</button>
    </div>
  );
}

describe("CreatorPortalProvider", () => {
  it("loads the dashboard once, and once more per range change", async () => {
    renderWithI18n(<CreatorPortalProvider><Probe /></CreatorPortalProvider>);
    await waitFor(() => expect(screen.getByTestId("name").textContent).toBe("Luna"));
    expect(mocks.api.dashboard).toHaveBeenCalledTimes(1);
    expect(mocks.api.dashboard.mock.calls[0][0]).toBe("30d");
    fireEvent.click(screen.getByText("seven"));
    await waitFor(() => expect(mocks.api.dashboard).toHaveBeenCalledTimes(2));
    expect(mocks.api.dashboard.mock.calls[1][0]).toBe("7d");
    expect(screen.getByTestId("range").textContent).toBe("7d");
  });

  it("surfaces not_a_creator", async () => {
    mocks.api.dashboard.mockRejectedValue(new ApiError({ status: 404, code: "not_a_creator", message: "no" }));
    renderWithI18n(<CreatorPortalProvider><Probe /></CreatorPortalProvider>);
    await waitFor(() => expect(screen.getByTestId("error").textContent).toBe("not_a_creator"));
  });

  it("refetches once for a burst of realtime events and routes reasons to subscribers", async () => {
    const onTax = vi.fn();
    renderWithI18n(<CreatorPortalProvider><Probe onTax={onTax} /></CreatorPortalProvider>);
    await waitFor(() => expect(screen.getByTestId("name").textContent).toBe("Luna"));
    vi.useFakeTimers();
    emit("ledger");
    emit("payout");
    emit("tax");
    expect(onTax).toHaveBeenCalledTimes(1);
    await act(async () => void vi.advanceTimersByTime(PORTAL_REFRESH_DEBOUNCE_MS + 10));
    expect(mocks.api.dashboard).toHaveBeenCalledTimes(2);
  });
});

describe("NotPartnerState", () => {
  it("explains and offers the contact e-mail", () => {
    renderWithI18n(<NotPartnerState />);
    expect(screen.getByText("This account is not a partner account")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Write to us" }).getAttribute("href")).toBe("mailto:partners@staryield.net");
  });
});

describe("LinkBuilder", () => {
  const link = { id: "l1", kind: "post" as const, label: "Pull", platform: "tiktok" as const, url: "https://staryield.net/r/luna/pull", display: "staryield.net/r/luna/pull", clicks: 0, signups: 0, paying: 0, net_sales_cents: 0 };

  it("validates before sending", async () => {
    renderWithI18n(<LinkBuilder mainDisplay="staryield.net/r/luna" onCreated={vi.fn()} />);
    fireEvent.click(screen.getByTestId("create-link"));
    expect(await screen.findByText("Choose where you are posting.")).toBeTruthy();
    expect(screen.getByText("Name this post.")).toBeTruthy();
    expect(mocks.api.createLink).not.toHaveBeenCalled();
  });

  it("creates a post link, shows it and reports it", async () => {
    mocks.api.createLink.mockResolvedValue(link);
    const onCreated = vi.fn();
    renderWithI18n(<LinkBuilder mainDisplay="staryield.net/r/luna" onCreated={onCreated} />);
    fireEvent.click(screen.getByTestId("platform-tiktok"));
    fireEvent.change(screen.getByTestId("post-name"), { target: { value: " Pull " } });
    fireEvent.click(screen.getByTestId("create-link"));
    await waitFor(() => expect(screen.getByTestId("link-created")).toBeTruthy());
    expect(mocks.api.createLink).toHaveBeenCalledWith({ platform: "tiktok", post_name: "Pull" });
    expect(onCreated).toHaveBeenCalledWith(link);
  });

  it("explains the daily limit", async () => {
    mocks.api.createLink.mockRejectedValue(new ApiError({ status: 429, code: "rate_limited", message: "slow down" }));
    renderWithI18n(<LinkBuilder mainDisplay="staryield.net/r/luna" onCreated={vi.fn()} />);
    fireEvent.click(screen.getByTestId("platform-x"));
    fireEvent.change(screen.getByTestId("post-name"), { target: { value: "Pull" } });
    fireEvent.click(screen.getByTestId("create-link"));
    expect(await screen.findByText("You reached today's limit of 50 post links. Try again tomorrow.")).toBeTruthy();
  });
});

describe("TaxFormCard", () => {
  const tax = dashboardFixture().tax;
  const choose = (file: File) => fireEvent.change(screen.getByTestId("tax-file-input"), { target: { files: [file] } });
  const renderCard = () => renderWithI18n(<CreatorPortalProvider><TaxFormCard tax={tax} /></CreatorPortalProvider>);

  it("rejects a wrong type without calling the API", async () => {
    renderCard();
    choose(new File(["x"], "form.docx", { type: "application/msword" }));
    expect((await screen.findByTestId("tax-problem")).textContent).toBe("Only PDF, JPG or PNG files can be uploaded.");
    expect(mocks.api.uploadTaxForm).not.toHaveBeenCalled();
  });

  it("uploads a PDF with the required kind and confirms", async () => {
    mocks.api.uploadTaxForm.mockResolvedValue({ tax: { ...tax, status: "submitted", kind: "w8ben" } });
    renderCard();
    choose(new File(["%PDF"], "w8.pdf", { type: "application/pdf" }));
    await waitFor(() => expect(screen.getByTestId("tax-done")).toBeTruthy());
    expect(mocks.api.uploadTaxForm.mock.calls[0][1]).toBe("w8ben");
  });

  it("shows the server's refusal", async () => {
    mocks.api.uploadTaxForm.mockRejectedValue(new ApiError({ status: 422, code: "validation_failed", message: "bad file" }));
    renderCard();
    choose(new File(["%PDF"], "w8.pdf", { type: "application/pdf" }));
    await waitFor(() => expect(screen.getByTestId("tax-problem").textContent).not.toBe(""));
  });
});

describe("BankDetailsCard", () => {
  const saved = { country: "DE", currency: "EUR", method: "international_wire" as const, account_holder: "Luna Vega", hint: "3000", updated_at: "2026-12-01T00:00:00Z" };
  const renderCard = () => renderWithI18n(<CreatorPortalProvider><BankDetailsCard /></CreatorPortalProvider>);

  it("shows the masked account with an update button", async () => {
    mocks.api.payoutAccount.mockResolvedValue(saved);
    renderCard();
    expect((await screen.findByTestId("bank-hint")).textContent).toContain("3000");
    fireEvent.click(screen.getByTestId("bank-edit"));
    expect(await screen.findByTestId("bank-form")).toBeTruthy();
  });

  it("maps client-side errors to the fields and does not call the API", async () => {
    mocks.api.payoutAccount.mockResolvedValue(null);
    renderCard();
    fireEvent.change(await screen.findByTestId("bank-country"), { target: { value: "US" } });
    fireEvent.change(await screen.findByTestId("bank-routing"), { target: { value: "021000022" } });
    fireEvent.click(screen.getByTestId("bank-save"));
    const routing = await screen.findByTestId("bank-routing");
    await waitFor(() => expect(routing.getAttribute("aria-invalid")).toBe("true"));
    expect(screen.getByText("This routing number does not look right: check the 9 digits.")).toBeTruthy();
    expect(mocks.api.savePayoutAccount).not.toHaveBeenCalled();
  });

  const fillUs = async (password?: string) => {
    fireEvent.change(await screen.findByTestId("bank-country"), { target: { value: "US" } });
    fireEvent.change(await screen.findByTestId("bank-holder"), { target: { value: "Luna Vega" } });
    fireEvent.change(screen.getByTestId("bank-routing"), { target: { value: "021000021" } });
    fireEvent.change(screen.getByTestId("bank-account"), { target: { value: "123456789" } });
    fireEvent.change(screen.getByTestId("address-line1"), { target: { value: "1 Main St" } });
    fireEvent.change(screen.getByTestId("address-city"), { target: { value: "Austin" } });
    fireEvent.change(screen.getByTestId("address-region"), { target: { value: "TX" } });
    fireEvent.change(screen.getByTestId("address-postal"), { target: { value: "73301" } });
    if (password) fireEvent.change(screen.getByTestId("bank-password"), { target: { value: password } });
  };

  it("saves a valid US account with the password and shows the masked view", async () => {
    mocks.api.payoutAccount.mockResolvedValue(null);
    mocks.api.savePayoutAccount.mockResolvedValue({ ...saved, country: "US", currency: "USD", hint: "6789" });
    renderCard();
    await fillUs("Correct-horse-1");
    fireEvent.click(screen.getByTestId("bank-save"));
    await waitFor(() => expect(screen.getByTestId("bank-saved")).toBeTruthy());
    expect(mocks.api.savePayoutAccount.mock.calls[0][0]).toMatchObject({ country: "US", currency: "USD", routing_number: "021000021", account_type: "checking", password: "Correct-horse-1" });
    // The password does not survive the save: editing again shows an empty field.
    fireEvent.click(screen.getByTestId("bank-edit"));
    fireEvent.change(await screen.findByTestId("bank-country"), { target: { value: "US" } });
    expect((screen.getByTestId("bank-password") as HTMLInputElement).value).toBe("");
  });

  it("requires the current password in the browser", async () => {
    mocks.api.payoutAccount.mockResolvedValue(null);
    renderCard();
    await fillUs();
    fireEvent.click(screen.getByTestId("bank-save"));
    const field = await screen.findByTestId("bank-password");
    await waitFor(() => expect(field.getAttribute("aria-invalid")).toBe("true"));
    expect(screen.getByText("Enter your current password.")).toBeTruthy();
    expect(mocks.api.savePayoutAccount).not.toHaveBeenCalled();
  });

  it("maps the API's 422 on the password to its field and empties it", async () => {
    mocks.api.payoutAccount.mockResolvedValue(null);
    mocks.api.savePayoutAccount.mockRejectedValue(
      new ApiError({ status: 422, code: "validation_failed", message: "Some fields need attention.", details: { fields: { password: "The password is incorrect." } } }),
    );
    renderCard();
    await fillUs("Wrong-password-1");
    fireEvent.click(screen.getByTestId("bank-save"));
    const field = (await screen.findByTestId("bank-password")) as HTMLInputElement;
    await waitFor(() => expect(field.getAttribute("aria-invalid")).toBe("true"));
    expect(screen.getByText("The password is incorrect.")).toBeTruthy();
    expect(field.value).toBe("");
  });

  it("shows the set-a-password guidance when the account has no password", async () => {
    mocks.api.payoutAccount.mockResolvedValue(null);
    mocks.api.savePayoutAccount.mockRejectedValue(new ApiError({ status: 409, code: "password_not_set", message: "no password" }));
    renderCard();
    await fillUs("Anything-1234");
    fireEvent.click(screen.getByTestId("bank-save"));
    expect(await screen.findByTestId("password-not-set")).toBeTruthy();
    expect(screen.getByTestId("create-password")).toBeTruthy();
  });
});
