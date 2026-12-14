import { useState } from "react";
import { useI18n } from "@/i18n/i18n-provider";
import { useSession } from "@/lib/auth/session-provider";
import type { DirectoryPage, DirectoryQuery } from "@/lib/api/types";
import { formatRating } from "@/lib/format";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from "@/components/ui/sheet";

export type Filters = Pick<DirectoryQuery, "skill" | "status" | "sort">;
export const specialties = [
  ["", "All"], ["Tarot Reading", "Tarot"], ["Astrology", "Astrology"], ["Numerology", "Numerology"],
  ["Love", "Love"], ["Career", "Career"], ["Dream Analysis", "Dreams"], ["Mediumship", "Mediumship"],
] as const;

export function DirectoryIntro({ summary }: { summary: DirectoryPage["summary"] }) {
  const { locale, text } = useI18n();
  const { wallet } = useSession();
  const [start, end] = text("find the reader who {emphasis} you", { emphasis: "|" }).split("|");
  return (
    <header className="directory-intro">
      <p className="sy-kicker">{text("Our advisors")}</p>
      <h1>{start}<em>{text("gets")}</em>{end}</h1>
      <p>{text("Tarot readers, astrologers and numerologists who have spent years doing this for real.")}
        {wallet && wallet.free_minutes > 0 && <> {text("Free minutes remaining: {count}", { count: wallet.free_minutes })}</>}
      </p>
      <ul>
        {summary && summary.average_rating > 0 && <li>{text("★ {value0} average rating", { value0: formatRating(summary.average_rating, locale) })}</li>}
        {summary && summary.readings > 0 && <li>{text("{count} readings across their careers", { count: summary.readings.toLocaleString(locale) })}</li>}
        <li>{text("Private live chats")}</li>
      </ul>
    </header>
  );
}

/** Only submit the three choices together. The same directory query drives manual filtering and matching. */
export function MatchCard({ filters, onApply }: { filters: Filters; onApply: (filters: Filters) => void }) {
  const { text } = useI18n();
  const [open, setOpen] = useState(false);
  return (
    <aside className="directory-match">
      <h2>{text("Not sure who to pick?")}</h2>
      <p>{text("Answer 3 quick questions and we’ll suggest a reader for you.")}</p>
      <p>{text("Choose a specialty, when to chat and what matters most to you.")}</p>
      <Sheet open={open} onOpenChange={setOpen}>
        <SheetTrigger asChild><Button variant="primary">{text("Find my match")}</Button></SheetTrigger>
        <SheetContent className="max-h-dvh overflow-y-auto bg-theme-surface pb-[max(1.5rem,env(safe-area-inset-bottom))]">
          <SheetHeader><SheetTitle>{text("Find my match")}</SheetTitle></SheetHeader>
          <form className="grid gap-6 px-5" onSubmit={(event) => {
            event.preventDefault();
            const data = new FormData(event.currentTarget);
            const sort = data.get("sort");
            const skill = specialties.find(([value]) => data.get("skill") === value)?.[0];
            onApply({
              skill: skill || undefined,
              status: data.get("status") === "online" ? "online" : undefined,
              sort: sort === "price" || sort === "rating" ? sort : undefined,
            });
            setOpen(false);
          }}>
            <label>{text("Which specialty interests you?")}
              <select className="directory-choice" name="skill" defaultValue={filters.skill}>
                {specialties.map(([value, label]) => <option key={value} value={value}>{text(label)}</option>)}
              </select>
            </label>
            <label>{text("When would you like to chat?")}
              <select className="directory-choice" name="status" defaultValue={filters.status}>
                <option value="">{text("Any time")}</option>
                <option value="online">{text("Online now")}</option>
              </select>
            </label>
            <label>{text("What matters most to you?")}
              <select className="directory-choice" name="sort" defaultValue={filters.sort}>
                <option value="">{text("Recommended")}</option>
                <option value="price">{text("Lowest price")}</option>
                <option value="rating">{text("Highest rating")}</option>
              </select>
            </label>
            <Button type="submit" variant="primary">{text("Show matches")}</Button>
          </form>
        </SheetContent>
      </Sheet>
    </aside>
  );
}

export function DirectorySteps() {
  const { text } = useI18n();
  return (
    <ol className="directory-steps">
      {[
        ["Pick someone who feels right", "Read their profile, reviews and price per minute."],
        ["Start a private chat", "Use any available free minutes first. You can try another reader at any time."],
        ["Keep going only if you want", "Continue with credits at the rate shown. End the chat any time."],
      ].map(([title, copy], index) => (
        <li key={title}><span aria-hidden>0{index + 1}</span><h2>{text(title)}</h2><p>{text(copy)}</p></li>
      ))}
    </ol>
  );
}
