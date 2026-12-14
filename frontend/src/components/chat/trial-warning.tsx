"use client";
import { useEffect, useRef, useState } from "react";
import { useI18n } from "@/i18n/i18n-provider";
import { chatQuiz } from "@/lib/quiz-analytics";
import { Button } from "@/components/ui/button";
import type { ChatSession } from "@/lib/api/types";

function chime() {
  if (typeof AudioContext === "undefined" || document.visibilityState !== "visible") return;
  try {
    const audio = new AudioContext();
    if (audio.state !== "running") {
      void audio.close();
      return;
    }
    const tone = audio.createOscillator(),
      gain = audio.createGain();
    tone.frequency.value = 660;
    gain.gain.setValueAtTime(0.04, audio.currentTime);
    gain.gain.exponentialRampToValueAtTime(0.001, audio.currentTime + 0.45);
    tone.connect(gain).connect(audio.destination);
    tone.onended = () => void audio.close();
    tone.start();
    tone.stop(audio.currentTime + 0.46);
  } catch {
    /* The visible warning works without audio. */
  }
}
export function isLastFreeMinute(session: ChatSession, free: number) {
  return (
    session.status === "active" &&
    free === 0 &&
    session.free_minutes_used > 0 &&
    session.billed_minutes === session.free_minutes_used &&
    !session.sponsored
  );
}
export function TrialWarning({
  userId,
  slug,
  rate,
  onRefill,
}: {
  userId: string;
  slug: string;
  rate: number;
  onRefill: () => void;
}) {
  const { text } = useI18n();
  const [dismissed, dismiss] = useState(false);
  const warned = useRef(false);
  useEffect(() => {
    if (warned.current) return;
    warned.current = true;
    chatQuiz(userId, slug, "ending");
    chime();
  }, [userId, slug]);
  if (dismissed) return null;
  return (
    <section role="status" className="shrink-0 border-y border-theme-border bg-theme-surface-2 px-4 py-3 text-center text-sm">
      <p className="font-semibold">{text("This is your last free minute.")}</p>
      <p>{text("After that, continuing costs {rate} credits per minute from your balance.", { rate })}</p>
      <div className="mt-2 flex flex-wrap justify-center gap-2">
        <Button variant="outlined" size="s" onClick={() => dismiss(true)}>
          {text("Keep going")}
        </Button>
        <Button variant="primary" size="s" onClick={onRefill}>
          {text("Top up credits")}
        </Button>
      </div>
    </section>
  );
}
