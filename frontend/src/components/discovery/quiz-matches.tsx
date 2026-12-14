"use client";
import Link from "next/link";
import { useEffect, useRef } from "react";
import { useI18n } from "@/i18n/i18n-provider";
import { BookButton } from "@/components/booking/book-button";
import { WaitlistScope } from "@/lib/booking/waitlist-provider";
import { useSession } from "@/lib/auth/session-provider";
import { ReaderAvatar } from "@/components/chat/reader-avatar";
import { useFeaturedAdvisors } from "@/lib/use-featured-advisors";
import { usePsychicsHref } from "@/lib/psychics-link";
import { loadDraft, saveDraft } from "@/lib/chat/drafts";
import { topics, clearQuiz, type Answers, type Journey, type Topic } from "@/lib/quiz";
import { handoff, recordQuiz } from "@/lib/quiz-analytics";
import { errorMessage } from "@/lib/api/errors";
import type { AdvisorCard } from "@/lib/api/types";

const specialty: Record<Topic, RegExp> = {
  love: /love|relation|compatib|soul|amour|amor/i,
  ex: /love|relation|break|soul|amor|amour/i,
  decision: /tarot|guidance|decision/i,
  career: /career|work|financ|money|travail|trabajo/i,
  purpose: /numerol|astro|path|purpose/i,
  curious: /astro|tarot|numerol/i,
};
function score(a: AdvisorCard, topic: Topic) {
  return (a.status === "online" ? 10 : 0) + (a.skills.some((s) => specialty[topic].test(s)) ? 3 : 0) + a.rating / 5;
}
export function QuizMatches({ answers, journey }: { answers: Answers; journey: Journey }) {
  const { text, locale } = useI18n();
  const { user } = useSession();
  const { data, error, reload, markOnline } = useFeaturedAdvisors(6);
  const href = usePsychicsHref();
  const topic = answers.topic ?? "curious";
  const readers = data?.items
    .slice()
    .sort((a, b) => score(b, topic) - score(a, topic))
    .slice(0, 3);
  const stage = readers?.some((a) => a.status === "online") ? "matches" : "unavailable";
  const entered = useRef(0);
  const seen = useRef<string | null>(null);
  useEffect(() => {
    if (!data || seen.current === stage) return;
    seen.current = stage;
    entered.current = performance.now();
    recordQuiz(journey, stage, "view");
  }, [data, stage, journey]);
  if (!readers)
    return error ? (
      <div role="alert">
        {text(errorMessage(error))}{" "}
        <button onClick={reload} className="underline">
          {text("Try again")}
        </button>
      </div>
    ) : (
      <p role="status">{text("Loading…")}</p>
    );
  function begin(slug: string) {
    if (!user) return;
    const id = "reader:" + slug;
    if (!loadDraft(user.id, id))
      saveDraft(
        user.id,
        id,
        text("Hi, I’d like to talk about {topic}. I prefer this kind of advice — {style}.", {
          topic: text(topics[topic]).toLocaleLowerCase(locale),
          style: text(answers.style).toLocaleLowerCase(locale),
        }),
      );
    recordQuiz(journey, stage, "advance", entered.current);
    handoff(journey, user.id, slug);
    clearQuiz();
  }
  return (
    <WaitlistScope>
      <small>{text("chosen for you")}</small>
      <h1>{stage === "matches" ? text("readers who get this") : text("our readers are with clients right now")}</h1>
      <p>
        {stage === "matches"
          ? text("Your opening message is a draft. Edit it before you send it.")
          : text("Join a waiting list or browse all readers.")}
      </p>
      <div className="quiz-readers">
        {readers.map((a) => (
          <article key={a.slug}>
            <ReaderAvatar image={a.image_url} initial={a.name[0]} className="h-24 w-16 rounded-xl" />
            <div>
              <Link className="font-display uppercase" href={`/${locale}/psychics/${a.slug}`}>
                {a.name}
              </Link>
              {a.reviews_count > 0 && (
                <div>
                  ★ {a.rating.toFixed(1)} ({a.reviews_count})
                </div>
              )}
              <i>{a.skills.map((s) => text(s)).join(" · ")}</i>
              <p>{text(a.status === "online" ? "Online" : a.status === "busy" ? "Busy" : "Offline")}</p>
              <BookButton
                advisor={a}
                placement="quiz"
                size="full"
                onAvailable={() => markOnline(a.slug)}
                onJoined={() => recordQuiz(journey, stage, "advance", entered.current)}
                onChat={() => begin(a.slug)}
              />
            </div>
          </article>
        ))}
      </div>
      <Link onClick={() => recordQuiz(journey, stage, "advance", entered.current)} href={href} className="underline">
        {text("see all readers")}
      </Link>
    </WaitlistScope>
  );
}
