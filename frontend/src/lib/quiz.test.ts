// @vitest-environment jsdom
import { describe, expect, it, vi } from "vitest";
import { entryTopic, initialAnswers, path, restoreQuiz, saveQuiz, toggleFeeling, validBirth, validName } from "./quiz";
import { recordQuiz } from "./quiz-analytics";
import { track } from "./analytics";

vi.mock("./analytics", () => ({ track: vi.fn(), analyticsOptedOut: () => false }));
const journey = { attempt: "80e5aeda-03c0-47b0-9379-1cca07d58e48", device: "phone", entry: "standard" } as const;
describe("start quiz", () => {
  it("skips only the steps outside the selected branch", () => {
    for (const topic of ["love", "ex", "decision", "career", "purpose"] as const) {
      const steps = path(entryTopic(topic), true, true);
      expect(steps).not.toContain("topic");
      expect(steps).not.toContain("signup");
      expect(steps.includes("sign")).toBe(topic === "love" || topic === "ex");
      expect(steps.includes("followup")).toBe(steps.includes("sign"));
    }
    expect(path(null, false, false)).toContain("signup");
    for (const bad of ["curious", "__proto__", ["love"], null]) expect(entryTopic(bad)).toBeNull();
  });
  it("uses real adult calendar dates and nonempty names", () => {
    expect(validBirth("2000-02-29")).toBe(true);
    for (const date of ["2001-02-29", "2025-01-01", "1899-12-31", ""]) expect(validBirth(date)).toBe(false);
    for (const name of [" ", "a".repeat(81), "a\nb"]) expect(validName(name)).toBe(false);
    expect(validName("Mía")).toBe(true);
  });
  it("keeps at most two distinct feelings", () => {
    const both = ["hopeful", "excited"];
    expect(toggleFeeling(both, "confused")).toEqual(both);
    expect(toggleFeeling(both, "hopeful")).toEqual(["excited"]);
  });
  it("expires saved progress and rejects damaged data", () => {
    const answers = initialAnswers("ex");
    expect(saveQuiz(journey, answers, "name")).toBe(true);
    expect(restoreQuiz(null)?.step).toBe("name");
    const now = vi.spyOn(Date, "now").mockReturnValue(Date.now() + 1800001);
    expect(restoreQuiz(null)).toBeNull();
    now.mockRestore();
    saveQuiz(journey, answers, "result");
    expect(restoreQuiz(null)).toBeNull();
  });
  it("never forwards extra state into analytics", () => {
    const data = { ...journey, name: "Maya", birth: "1995-08-02" };
    recordQuiz(data, "birth", "view");
    expect(track).toHaveBeenCalledWith("quiz_progress", { ...journey, step: "birth", action: "view" });
  });
});
