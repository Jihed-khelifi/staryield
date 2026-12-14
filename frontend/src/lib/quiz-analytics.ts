import { track, analyticsOptedOut } from "./analytics";
import type { Journey, Step } from "./quiz";

export type QuizStage = Step | "unavailable" | "handoff" | "ending" | "refill" | "checkout" | "resume";
type Action = "view" | "advance" | "invalid" | "back" | "exit" | "resume";
export function recordQuiz(journey: Journey, step: QuizStage, action: Action, entered?: number) {
  const { attempt, device, entry } = journey;
  track("quiz_progress", {
    attempt,
    device,
    entry,
    step,
    action,
    ...(entered !== undefined && action === "advance" ? { duration_ms: Math.round(performance.now() - entered) } : {}),
  });
}
const key = "sy.quiz.chat";
export function handoff(journey: Journey, userId: string, slug: string) {
  if (analyticsOptedOut()) return;
  recordQuiz(journey, "handoff", "view");
  try {
    sessionStorage.setItem(key, JSON.stringify({ journey, userId, slug, expires: Date.now() + 86400000 }));
  } catch {
    /* Continue to chat. */
  }
}
export function chatQuiz(
  userId: string,
  slug: string,
  step: "ending" | "refill" | "checkout" | "resume",
  action: Action = "view",
) {
  try {
    const saved = JSON.parse(sessionStorage.getItem(key) ?? "null");
    if (!saved) return;
    if (analyticsOptedOut() || saved.userId !== userId || saved.expires < Date.now()) {
      sessionStorage.removeItem(key);
      return;
    }
    if (saved.slug !== slug) return;
    recordQuiz(saved.journey, step, action);
    if (step === "resume") sessionStorage.removeItem(key);
  } catch {
    /* Ignore unavailable storage. */
  }
}
