import { isSign } from "./astro/zodiac";
import type { ZodiacSign } from "./api/astrology";
import { minimumAdultDate, parseIsoDate, validBirthDate } from "./calculators";

export const topics = {
  love: "love and relationships",
  ex: "an ex, or someone I can’t let go of",
  decision: "a big decision",
  career: "career and money",
  purpose: "my purpose and path",
  curious: "I’m just curious",
};
export type Topic = keyof typeof topics;
export function entryTopic(value: unknown): Topic | null {
  return typeof value === "string" && Object.hasOwn(topics, value) && value !== "curious" ? (value as Topic) : null;
}
export const followups = {
  love: ["single and hoping", "talking to someone new", "in a relationship", "married", "it’s complicated"],
  ex: ["less than a month", "a few months", "over a year", "it’s on and off"],
};
export const feelings = [
  "confused",
  "anxious",
  "hopeful",
  "stuck",
  "heartbroken",
  "excited",
  "ready for a change",
  "a bit of everything",
];
export const experiences = ["yes, many times", "once or twice", "never, this is my first"];
export const styles = ["gentle and nurturing", "honest and direct", "a bit of both"];
export const hints = ["take it slow, be kind", "tell me straight", "read the room"];
export type Answers = {
  topic: Topic | null;
  followup: string;
  name: string;
  birth: string;
  sun?: ZodiacSign;
  uncertain?: boolean;
  other?: ZodiacSign;
  feelings: string[];
  experience: string;
  style: string;
};
export function initialAnswers(topic: Topic | null): Answers {
  return { topic, followup: "", name: "", birth: "", feelings: [], experience: "", style: "" };
}
export function path(topic: Topic | null, prefilled: boolean, member: boolean): readonly Step[] {
  const relationship = topic === "love" || topic === "ex";
  return steps.filter(
    (step) =>
      !(
        (prefilled && step === "topic") ||
        (!relationship && (step === "sign" || step === "followup")) ||
        (member && step === "signup")
      ),
  );
}
export function validName(s: string) {
  return !!s.trim() && s.length <= 80 && !/\p{Cc}/u.test(s);
}
export function validBirth(s: string) {
  const parts = parseIsoDate(s);
  return !!parts && validBirthDate(parts[2], parts[1], parts[0]) && s <= minimumAdultDate();
}
export function toggleFeeling(current: string[], choice: string) {
  if (current.includes(choice)) return current.filter((c) => c !== choice);
  return current.length < 2 && feelings.includes(choice) ? [...current, choice] : current;
}

export const steps = [
  "welcome",
  "topic",
  "followup",
  "reassurance",
  "name",
  "birth",
  "reveal",
  "sign",
  "feelings",
  "reflection",
  "experience",
  "style",
  "loading",
  "result",
  "signup",
  "matches",
] as const;
export type Step = (typeof steps)[number];
export type Journey = { attempt: string; device: "phone" | "desktop"; entry: "standard" | "prefilled" };
export type Saved = { journey: Journey; answers: Answers; step: Step; expires: number };
const key = "sy.quiz.v1";
export function saveQuiz(journey: Journey, answers: Answers, step: Step) {
  try {
    sessionStorage.setItem(key, JSON.stringify({ journey, answers, step, expires: Date.now() + 1800000 }));
    return true;
  } catch {
    return false;
  }
}
export function clearQuiz() {
  try {
    sessionStorage.removeItem(key);
  } catch {
    /* Storage may be disabled. */
  }
}
export function restoreQuiz(topic: Topic | null): Saved | null {
  try {
    const s: Saved = JSON.parse(sessionStorage.getItem(key) ?? "null");
    if (!s) return null;
    const { step, answers: a, journey: j } = s;
    if (
      s.expires > Date.now() &&
      s.expires <= Date.now() + 1800000 &&
      typeof j.attempt === "string" &&
      ["phone", "desktop"].includes(j.device) &&
      ["standard", "prefilled"].includes(j.entry) &&
      (!topic || (a.topic === topic && j.entry === "prefilled")) &&
      steps.includes(step) &&
      path(a.topic, j.entry === "prefilled", false).includes(step) &&
      (a.topic === null ? ["topic", "welcome"].includes(step) : Object.hasOwn(topics, a.topic)) &&
      typeof a.name === "string" &&
      typeof a.birth === "string" &&
      Array.isArray(a.feelings) &&
      a.feelings.length <= 2 &&
      a.feelings.every((f) => feelings.includes(f)) &&
      (steps.indexOf(step) <= steps.indexOf("name") || validName(a.name)) &&
      (steps.indexOf(step) <= steps.indexOf("birth") || (validBirth(a.birth) && a.sun && isSign(a.sun)))
    )
      return s;
  } catch {
    /* Ignore corrupt or unavailable storage. */
  }
  clearQuiz();
  return null;
}
