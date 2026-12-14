"use client";
import { useEffect, useRef, useState, type CSSProperties, type ReactNode } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { Check, ChevronLeft, LoaderCircle } from "lucide-react";
import { useI18n } from "@/i18n/i18n-provider";
import { useToast } from "@/components/feedback/toast-provider";
import { useBookingViewer } from "@/lib/booking/booking-viewer";
import { newId } from "@/lib/api/client";
import { astroApi } from "@/lib/api/astrology";
import { isSign, SIGNS } from "@/lib/astro/zodiac";
import { minimumAdultDate } from "@/lib/calculators";
import { Button } from "@/components/ui/button";
import {
  clearQuiz,
  experiences,
  feelings,
  followups,
  hints,
  initialAnswers,
  path,
  restoreQuiz,
  saveQuiz,
  steps,
  styles,
  toggleFeeling,
  topics,
  validBirth,
  validName,
  type Answers,
  type Journey,
  type Step,
  type Topic,
} from "@/lib/quiz";
import { recordQuiz } from "@/lib/quiz-analytics";
import { Reading, Glyph, Wheel } from "./quiz-reading";
import { QuizSignup } from "./quiz-signup";
import { QuizMatches } from "./quiz-matches";

const reassurance = {
  love: "Matters of the heart are what people bring to our readers most. You don’t need the perfect words. Just start where you are.",
  ex: "Letting go is rarely a straight line. Our readers have walked a lot of people through exactly this, without judgement.",
  decision: "When every option feels heavy, a second perspective helps. We’ll match you with someone who’s good at clarity.",
  career: "Work and money questions are some of the most practical readings we do. Expect straight answers, not riddles.",
  purpose: "Feeling unsure about your path is often the start of something. Let’s look at what your chart says first.",
  curious: "Perfect. Curiosity is the best way in. Let’s start with what the stars already say about you.",
};
function Heading({ title, children }: { title: string; children?: ReactNode }) {
  const { text } = useI18n();
  const [left, accent, right] = text(title).split("*");
  return (
    <>
      <h1>
        {left}
        {accent && <em>{accent}</em>}
        {right}
      </h1>
      {children && <p>{children}</p>}
    </>
  );
}
export function StartGuide({ topic }: { topic: Topic | null }) {
  const { locale, text } = useI18n();
  const router = useRouter();
  const toast = useToast();
  const { session, freeMinutes, signupOfferMinutes, freeMode } = useBookingViewer();
  const member = session === "authenticated";
  const minutes = freeMode ? 0 : member ? freeMinutes : signupOfferMinutes;
  const [a, set] = useState<Answers>(() => initialAnswers(topic));
  const [current, go] = useState<Step>("welcome");
  const [journey, begin] = useState<Journey | null>(null);
  const [error, report] = useState("");
  const [busy, pending] = useState(false);
  const step = current === "signup" && member ? "matches" : current === "matches" && !member ? "signup" : current;
  const visited = useRef<Step | null>(null);
  const entered = useRef(0);
  const cancel = useRef<AbortController | null>(null);

  const root = useRef<HTMLElement>(null);
  const year = new Date().getFullYear() + 1;
  const sequence = path(a.topic, journey?.entry === "prefilled", member);
  const index = sequence.indexOf(step);
  const progress = (100 * index) / Math.max(1, sequence.length - 2);
  useEffect(() => {
    let alive = true;
    queueMicrotask(() => {
      if (!alive) return;
      const saved = restoreQuiz(topic);
      if (saved) {
        set(saved.answers);
        go(saved.step);
        begin(saved.journey);
        recordQuiz(saved.journey, saved.step, "resume");
        clearQuiz();
      } else
        begin({
          attempt: newId(),
          entry: topic ? "prefilled" : "standard",
          device: window.matchMedia("(min-width:768px)").matches ? "desktop" : "phone",
        });
    });
    return () => {
      alive = false;
      cancel.current?.abort();
    };
  }, [topic]);
  useEffect(() => {
    if (!journey || session === "loading" || visited.current === step) return;
    if (visited.current === "signup" && step === "matches") recordQuiz(journey, "signup", "advance", entered.current);
    if (step !== "matches") recordQuiz(journey, step, "view");
    if (visited.current) root.current?.focus({ preventScroll: true });
    window.scrollTo({ top: 0, behavior: "instant" });
    visited.current = step;
    entered.current = performance.now();
  }, [journey, step, session]);
  useEffect(() => {
    if (step !== "loading" || !journey) return;
    const id = window.setTimeout(() => {
      recordQuiz(journey, "loading", "advance", entered.current);
      go("result");
    }, 2400);
    return () => window.clearTimeout(id);
  }, [step, journey]);

  const offer = minutes
    ? text("your first {count} minutes are free", { count: minutes })
    : freeMode
      ? text("Chat is free right now")
      : null;
  const ready = journey && session !== "loading";
  function invalid(message = "") {
    if (journey) recordQuiz(journey, step, "invalid");
    report(message);
  }
  function advance() {
    if (!journey) return;
    recordQuiz(journey, step, "advance", entered.current);
    report("");
    pending(false);
    go(sequence[index + 1] ?? "matches");
  }
  // Resolve the branch after the selected topic has been committed.
  useEffect(() => {
    if (!busy || !journey || step === "birth") return;
    const timer = window.setTimeout(() => {
      recordQuiz(journey, step, "advance", entered.current);
      pending(false);
      go(path(a.topic, journey.entry === "prefilled", member)[index + 1]);
    }, 250);
    return () => window.clearTimeout(timer);
  }, [busy, journey, step, a.topic, member, index]);
  function save() {
    if (!journey || !saveQuiz(journey, a, step)) {
      report(text("This tab can’t save your progress. Allow storage or continue here."));
      return false;
    }
    return true;
  }
  function exit() {
    if (!journey) return;
    if (step !== "welcome" && !save()) return;
    if (step !== "welcome") toast.show({ tone: "success", message: text("Your progress is saved in this tab for 30 minutes.") });
    recordQuiz(journey, step, "exit");
    router.push("/" + locale);
  }
  function back() {
    if (!journey || busy) return;
    if (index <= 0) {
      exit();
      return;
    }
    recordQuiz(journey, step, "back");
    report("");
    go(step === "matches" ? "result" : sequence[index - (step === "result" ? 2 : 1)]);
  }
  function choices(values: string[], selected: string, onSelect: (s: string) => void, details?: string[]) {
    return (
      <div className="quiz-options">
        {values.map((choice, i) => (
          <button
            key={choice}
            type="button"
            disabled={busy}
            aria-pressed={selected === choice}
            onClick={() => {
              onSelect(choice);
              pending(true);
            }}
          >
            <span>
              {text(choice)}
              {details && <i>{text(details[i])}</i>}
            </span>
            {selected === choice && <Check size={18} aria-hidden />}
          </button>
        ))}
      </div>
    );
  }
  async function submit() {
    if (!ready || busy) return;
    if (step === "name") {
      if (!validName(a.name)) {
        invalid(text("Enter a first name or nickname, up to 80 characters."));
        return;
      }
      set({ ...a, name: a.name.trim() });
    }
    if (step === "birth") {
      if (!validBirth(a.birth)) {
        invalid(text("Choose a valid birth date from 1900 onwards. You must be at least 18."));
        return;
      }
      const controller = new AbortController();
      cancel.current = controller;
      pending(true);
      report("");
      try {
        const result = await astroApi.sunSign({ birth_date: a.birth }, controller.signal);
        if (!isSign(result.sun_sign)) throw new Error("unknown sign");
        set({ ...a, sun: result.sun_sign, uncertain: result.uncertain });
      } catch {
        if (!controller.signal.aborted) {
          pending(false);
          report(text("We couldn’t calculate your sign. Try again."));
        }
        return;
      }
    }
    if (step === "feelings" && !a.feelings.length) {
      invalid(text("Choose at least one feeling."));
      return;
    }
    advance();
  }
  function action(label = "Continue", note?: string) {
    return (
      <div className="quiz-dock">
        <Button variant="primary" type="button" className="quiz-cta" disabled={!ready || busy} onClick={submit}>
          {busy ? <LoaderCircle className="animate-spin" aria-label={text("Loading…")} /> : <span>{text(label)}</span>}
        </Button>
        {note && <p className="quiz-note">{text(note)}</p>}
      </div>
    );
  }
  function content() {
    switch (step) {
      case "welcome":
        return (
          <>
            <Wheel />
            <small>{text("your free reading")}</small>
            <Heading title="let’s find the *right* reader for you">
              {text(
                "A few gentle questions, about 60 seconds. Then we’ll show you what your chart says and who’s best placed to help.",
              )}
            </Heading>
            <ul className="quiz-list">
              {[text("private and personal"), text("no card needed"), offer].map(
                (line) =>
                  line && (
                    <li key={line}>
                      <Check size={16} />
                      {line}
                    </li>
                  ),
              )}
            </ul>
            {action("begin")}
            {!member && (
              <Link href={`/${locale}/login?next=/${locale}/start`} className="quiz-login underline">
                {text("Already have an account? Log in")}
              </Link>
            )}
          </>
        );
      case "topic":
        return (
          <>
            <Heading title="what’s on your *mind* lately?">
              {text("Pick the one that feels closest. You can talk about anything later.")}
            </Heading>
            {choices(Object.values(topics), a.topic ? topics[a.topic] : "", (s) => {
              const topic = (Object.keys(topics) as Topic[]).find((k) => topics[k] === s)!;
              set({ ...a, topic, followup: "", other: undefined });
            })}
          </>
        );
      case "followup":
        return (
          <>
            <Heading title={a.topic === "love" ? "where are things *right now*?" : "how long ago did it *end*?"} />
            {choices(a.topic === "love" ? followups.love : followups.ex, a.followup, (s) => set({ ...a, followup: s }))}
          </>
        );
      case "reassurance":
        return (
          <>
            <div className="quiz-star" aria-hidden>
              ✷
            </div>
            <Heading title="you’re in the *right* place.">{text(reassurance[a.topic ?? "curious"])}</Heading>
            {action()}
          </>
        );
      case "name":
      case "birth": {
        const name = step === "name";
        return (
          <>
            {name ? (
              <Heading title="what should we *call* you?">{text("A first name or nickname is perfect.")}</Heading>
            ) : (
              <Heading title="when did your *story* begin?">
                {text("Your birth date gives you your sun sign, your life path and your {year} year. It stays private.", {
                  year,
                })}
              </Heading>
            )}
            <form
              key={step}
              noValidate
              onSubmit={(e) => {
                e.preventDefault();
                void submit();
              }}
              className="quiz-field"
            >
              <label htmlFor="quiz-input">{text(name ? "First name" : "Date of birth")}</label>
              <input
                id="quiz-input"
                {...(name
                  ? { type: "text", autoComplete: "given-name", maxLength: 80 }
                  : { type: "date", autoComplete: "bday", min: "1900-01-01", max: minimumAdultDate() })}
                disabled={busy}
                value={a[step]}
                required
                aria-invalid={!!error}
                aria-describedby={error ? "quiz-error" : undefined}
                onChange={(e) => {
                  report("");
                  set({ ...a, [step]: e.target.value });
                }}
              />
              <button className="sr-only" tabIndex={-1} type="submit">
                {text("Continue")}
              </button>
            </form>
            {!name && (
              <p className="quiz-note">{text("Birth time and place can come later. They make your chart more detailed.")}</p>
            )}
            {action(error && !name && validBirth(a.birth) ? "Try again" : "Continue")}
          </>
        );
      }
      case "reveal":
        return (
          <>
            <Reading a={a} year={year} reveal />
            {action()}
          </>
        );
      case "sign":
        return (
          <>
            <Heading title="and *their* sign?">{text("If you know it. It shows us how your energies meet.")}</Heading>
            <div className="quiz-signs">
              {SIGNS.map((s) => (
                <button
                  key={s}
                  type="button"
                  aria-pressed={a.other === s}
                  onClick={() => set({ ...a, other: a.other === s ? undefined : s })}
                >
                  <Glyph sign={s} />
                  {text(s)}
                </button>
              ))}
            </div>
            <button
              className="underline min-h-11"
              onClick={() => {
                set({ ...a, other: undefined });
                advance();
              }}
            >
              {text("I don’t know their sign")}
            </button>
            {action()}
          </>
        );
      case "feelings":
        return (
          <>
            <Heading title="how does it *feel* right now?">{text("choose up to two.")}</Heading>
            <div className="quiz-chips">
              {feelings.map((f) => (
                <button
                  key={f}
                  disabled={a.feelings.length >= 2 && !a.feelings.includes(f)}
                  aria-pressed={a.feelings.includes(f)}
                  onClick={() => {
                    report("");
                    set({ ...a, feelings: toggleFeeling(a.feelings, f) });
                  }}
                >
                  {text(f)}
                </button>
              ))}
            </div>
            {action()}
          </>
        );
      case "reflection":
        return (
          <>
            <h1>
              {text(a.feelings[0])}
              {a.feelings[1] && (
                <>
                  {" "}
                  <em>{text("and")}</em> {text(a.feelings[1]).toLocaleLowerCase(locale)}
                </>
              )}
              . {text("that’s very human.")}
            </h1>
            <p>{text("Part of you may already know, and part of you wants to be sure. That’s exactly where a reading helps.")}</p>
            <ol className="quiz-list">
              {[
                text("it’s a private chat with a real reader."),
                text("you share only what you want to share."),
                text("stop any time.") + " " + (offer ?? ""),
              ].map((line, i) => (
                <li key={line}>
                  <b>0{i + 1}</b>
                  {line}
                </li>
              ))}
            </ol>
            {action()}
          </>
        );
      case "experience":
        return (
          <>
            <Heading title="have you had a reading *before*?" />
            {choices(experiences, a.experience, (s) => set({ ...a, experience: s }))}
          </>
        );
      case "style":
        return (
          <>
            <Heading title="how do you like your *advice*?" />
            {choices(styles, a.style, (s) => set({ ...a, style: s }), hints)}
          </>
        );
      case "loading":
        return (
          <>
            <Wheel />
            <Heading title="reading your *chart*" />
            <ul role="status" className="quiz-list">
              {[
                text("your sun sign and life path"),
                text("your {year} personal year", { year }),
                text("readers who fit your question"),
              ].map((line) => (
                <li key={line}>
                  <Check size={18} />
                  {line}
                </li>
              ))}
            </ul>
          </>
        );
      case "result":
        return (
          <>
            <Reading a={a} year={year} reveal={false} />
            {action(member ? "see my readers" : "save my reading", "For reflection and entertainment only.")}
          </>
        );
      case "signup":
        return <QuizSignup name={a.name} birth={a.birth} minutes={minutes} save={save} invalid={invalid} />;
      case "matches":
        return journey && <QuizMatches answers={a} journey={journey} />;
    }
  }
  return (
    <main
      ref={root}
      tabIndex={-1}
      className="quiz"
      data-step={step}
      style={{ "--shade": Math.round((100 * steps.indexOf(step)) / (steps.length - 1)) + "%" } as CSSProperties}
    >
      <header>
        <button type="button" className="quiz-back" disabled={!ready || busy} onClick={back} aria-label={text("Back")}>
          <ChevronLeft size={21} strokeWidth={1.3} />
        </button>
        <span>{text("Staryield")}</span>
        <button type="button" disabled={!ready || busy} onClick={exit}>
          {text("save and exit")}
        </button>
      </header>
      <section aria-live="polite" key={step}>
        {step !== "welcome" && <progress value={Math.min(100, progress)} max={100} aria-label={text("Progress")} />}
        {content()}
        {error && (
          <div role="alert" id="quiz-error">
            {error}
          </div>
        )}
      </section>
    </main>
  );
}
