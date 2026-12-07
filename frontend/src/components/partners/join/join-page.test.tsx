// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, screen, waitFor } from "@testing-library/react";

import { ApiError } from "@/lib/api/errors";
import { dashboardFixture } from "@/test/creator-fixtures";
import { renderWithI18n } from "@/test/render";

const mocks = vi.hoisted(() => ({
  api: { invite: vi.fn(), accept: vi.fn() },
  replace: vi.fn(),
  updateUser: vi.fn(),
  session: { status: "authenticated", user: { id: "u1" } } as { status: string; user: { id: string } | null },
}));
vi.mock("@/lib/api/creators", async (importActual) => ({ ...(await importActual<typeof import("@/lib/api/creators")>()), creatorsApi: mocks.api }));
// The router's query follows the address the test sets.
vi.mock("next/navigation", () => ({ useRouter: () => ({ replace: mocks.replace }), useSearchParams: () => new URLSearchParams(window.location.search) }));
vi.mock("@/lib/auth/session-provider", () => ({ useSession: () => ({ ...mocks.session, updateUser: mocks.updateUser }) }));
vi.mock("@/components/layout/public-frame", () => ({ PublicFrame: ({ children }: { children: React.ReactNode }) => <div>{children}</div> }));

import { inviteTokenFromParams, JoinPage } from "@/components/partners/join/join-page";

const invite = (over = {}) => ({
  display_name: "Luna Vega",
  email_hint: "l***@example.com",
  founding: true,
  terms: dashboardFixture().terms,
  agreement_version: "2026-12-01",
  status: "valid" as const,
  ...over,
});

beforeEach(() => {
  mocks.api.invite.mockReset();
  mocks.api.accept.mockReset();
  mocks.replace.mockReset();
  mocks.updateUser.mockReset();
  mocks.session.status = "authenticated";
  mocks.session.user = { id: "u1" };
  window.history.pushState({}, "", "/en/partners/join?token=tok1234567890abcdef");
});
afterEach(cleanup);

describe("inviteTokenFromParams", () => {
  it("reads a sane token only", () => {
    const read = (search: string) => inviteTokenFromParams(new URLSearchParams(search));
    expect(read("?token=abc_DEF-123456789")).toBe("abc_DEF-123456789");
    expect(read("?token=")).toBeNull();
    expect(read("")).toBeNull();
    expect(read("?token=short")).toBeNull();
    expect(read("?token=abc<script>1234567890")).toBeNull();
  });
});

describe("JoinPage", () => {
  it("explains an incomplete link", () => {
    window.history.pushState({}, "", "/en/partners/join");
    renderWithI18n(<JoinPage />);
    expect(screen.getByTestId("invite-missing")).toBeTruthy();
    expect(mocks.api.invite).not.toHaveBeenCalled();
  });

  it("offers sign in and sign up that come back with the token when signed out", async () => {
    mocks.session.status = "anonymous";
    mocks.session.user = null;
    mocks.api.invite.mockResolvedValue(invite({ status: "sign_in_required" }));
    renderWithI18n(<JoinPage />);
    const login = await screen.findByTestId("invite-login");
    expect(decodeURIComponent(login.getAttribute("href") ?? "")).toContain("/en/partners/join?token=tok1234567890abcdef");
    expect(screen.getByTestId("invite-signup").getAttribute("href")).toContain("token%3Dtok1234567890abcdef");
  });

  it.each(["expired", "used", "email_mismatch"] as const)("shows the %s state without the accept form", async (status) => {
    mocks.api.invite.mockResolvedValue(invite({ status }));
    renderWithI18n(<JoinPage />);
    expect(await screen.findByTestId(`invite-${status}`)).toBeTruthy();
    expect(screen.queryByTestId("invite-accept-form")).toBeNull();
  });

  it("needs the checkbox, then accepts the agreement version and opens the portal", async () => {
    mocks.api.invite.mockResolvedValue(invite());
    mocks.api.accept.mockResolvedValue(dashboardFixture());
    renderWithI18n(<JoinPage />);
    const accept = await screen.findByTestId("invite-accept");
    expect((accept as HTMLButtonElement).disabled).toBe(true);
    fireEvent.click(screen.getByTestId("invite-agree"));
    fireEvent.click(accept);
    await waitFor(() => expect(mocks.replace).toHaveBeenCalledWith("/en/partners"));
    expect(mocks.api.accept).toHaveBeenCalledWith({ token: "tok1234567890abcdef", agreement_version: "2026-12-01" });
    expect(mocks.updateUser).toHaveBeenCalled();
  });

  it("shows the API's refusal and lets the person retry", async () => {
    mocks.api.invite.mockResolvedValue(invite());
    mocks.api.accept.mockRejectedValue(new ApiError({ status: 409, code: "agreement_outdated", message: "old" }));
    renderWithI18n(<JoinPage />);
    fireEvent.click(await screen.findByTestId("invite-agree"));
    fireEvent.click(screen.getByTestId("invite-accept"));
    expect((await screen.findByTestId("invite-error")).textContent).not.toBe("");
    expect((screen.getByTestId("invite-accept") as HTMLButtonElement).disabled).toBe(false);
    expect(mocks.replace).not.toHaveBeenCalled();
  });

  it("says a used link was used, and an unknown one is no longer valid, with a way to ask for a new one", async () => {
    mocks.api.invite.mockResolvedValue(invite({ status: "used" }));
    renderWithI18n(<JoinPage />);
    expect((await screen.findByTestId("invite-used")).textContent).toContain("already used");
    cleanup();

    mocks.api.invite.mockRejectedValue(new ApiError({ status: 404, code: "not_found", message: "Invitation not found." }));
    renderWithI18n(<JoinPage />);
    const unknown = await screen.findByTestId("invite-unknown");
    expect(unknown.textContent).toContain("no longer valid");
    expect(unknown.querySelector("a[href^='mailto:']")).toBeTruthy();
  });

  it("offers a retry when the lookup itself failed", async () => {
    mocks.api.invite.mockRejectedValue(new ApiError({ status: 503, code: "unavailable", message: "down" }));
    renderWithI18n(<JoinPage />);
    expect(await screen.findByRole("button", { name: /try again/i })).toBeTruthy();
    expect(screen.queryByTestId("invite-unknown")).toBeNull();
  });
});
