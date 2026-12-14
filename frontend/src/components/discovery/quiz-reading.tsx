import "./wheel.css";
import Image from "next/image";
import { useState } from "react";
import { downloadBlob } from "@/lib/share/share-actions";
import { useI18n } from "@/i18n/i18n-provider";
import { lifePath, personalCycles } from "@/lib/calculators";
import { SIGNS, SIGN_INSIGHT } from "@/lib/astro/zodiac";
import { zodiacIconUrl } from "@/lib/astro-icons";
import { topics, type Answers } from "@/lib/quiz";

export function Glyph({ sign }: { sign: string }) {
  const src = zodiacIconUrl(sign);
  // R2 serves the SVGs for normal images without cross-origin mask access.
  return src ? <Image src={src} width={48} height={48} alt="" unoptimized loading="eager" className="quiz-glyph dark:invert" /> : null;
}
export function Wheel() {
  return (
    <div className="quiz-wheel" aria-hidden>
      {SIGNS.map((sign, i) => (
        <span key={sign} style={{ transform: `rotate(${i * 30}deg)` }}>
          <Glyph sign={sign} />
        </span>
      ))}
    </div>
  );
}
const paths: Record<number, string> = {
  1: "Your path asks you to take the lead.",
  2: "Your path asks you to listen without losing your own voice.",
  3: "Your path comes alive when you express yourself.",
  4: "Your strength is building something that lasts.",
  5: "Your path needs room for change.",
  6: "You care deeply, but you need care too.",
  7: "You look beneath the surface before you trust.",
  8: "You find meaning in turning ambition into action.",
  9: "Your path invites you to let go with compassion.",
  11: "Your intuition needs quiet to be heard.",
  22: "You see how a big idea could become real.",
  33: "You teach others through the way you care.",
};
const cycles = [
  "",
  "start something of your own",
  "make room for partnership",
  "say what you feel",
  "build a steady foundation",
  "explore a new direction",
  "care for your closest ties",
  "take time to reflect",
  "decide what success means to you",
  "let an old chapter close",
];
const prompts = {
  love: "What would it feel like to be met halfway?",
  ex: "What do you miss most about that chapter?",
  career: "What would make your work feel worth the effort?",
  decision: "What would you choose if nobody else had a vote?",
  purpose: "When do you feel most like yourself?",
  curious: "Which part of your story would you like to understand better?",
};
export function Reading({ a, year, reveal }: { a: Answers; year: number; reveal: boolean }) {
  const { text, locale } = useI18n();
  const [failed, fail] = useState(false);
  if (!a.sun || !a.topic) return null;
  const sun = text(a.sun);
  const life = lifePath(a.birth);
  const cycle = personalCycles(a.birth, year + "-01-01").personalYear;
  const body = [
    text(paths[life]),
    text("In {year}, your personal year invites you to {theme}.", { year, theme: text(cycles[cycle]) }),
    text(prompts[a.topic]),
  ].join(" ");
  const connection = a.other
    ? text("Explore the connection between {first} and {second} with your reader.", { first: sun, second: text(a.other) })
    : "";
  const note = a.uncertain ? text("Your sign may change with your birth time and place.") : "";
  function download() {
    const lines = [
      text("Staryield"),
      text("sun in {sign}", { sign: sun }),
      text("life path {number}", { number: life }),
      year + " · " + text("year {number}", { number: cycle }),
      note,
      text(SIGN_INSIGHT[a.sun!]),
      body,
      connection,
      text("For reflection and entertainment only."),
    ];
    try {
      downloadBlob(new Blob([lines.filter(Boolean).join("\n\n")], { type: "text/plain;charset=utf-8" }), "staryield.txt");
      fail(false);
    } catch {
      fail(true);
    }
  }
  const uncertainty = a.uncertain ? <p className="quiz-note">{note}</p> : null;
  if (reveal)
    return (
      <>
        <small>{text("{name}, here’s a start", { name: a.name })}</small>
        <div className="quiz-sun">
          <Glyph sign={a.sun} />
        </div>
        <h1>
          <em>{sun}</em>, {text("life path {number}", { number: life }).toLocaleLowerCase(locale)}.
        </h1>
        <p>
          {text(SIGN_INSIGHT[a.sun])} {text(paths[life])}
        </p>
        {uncertainty}
        <div className="quiz-chips">
          <span>{text("sun in {sign}", { sign: sun })}</span>
          <span>{text("life path {number}", { number: life })}</span>
        </div>
      </>
    );
  return (
    <>
      <small>{text("{name}’s reading", { name: a.name })}</small>
      <h1>{text("here’s what your chart says")}</h1>
      <article className="quiz-result">
        <dl>
          {[
            [text("Sun"), sun],
            [text("Life Path"), life],
            [year, text("year {number}", { number: cycle })],
          ].map(([label, value]) => (
            <div key={label}>
              <dt>{label}</dt>
              <dd>{value}</dd>
            </div>
          ))}
        </dl>
        <small>{text(topics[a.topic])}</small>
        <p>{body}</p>
        {connection && <p>{connection}</p>}
        {uncertainty}
        <button type="button" className="quiz-preview w-full" onClick={download}>
          {text("Download my reading")}
        </button>
        {failed && <p role="alert">{text("Use the print menu to save your reading if the download fails.")}</p>}
      </article>
    </>
  );
}
