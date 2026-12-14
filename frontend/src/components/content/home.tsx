"use client";
import { useI18n } from "@/i18n/i18n-provider";
import { Check, Compass, MessageCircle, Orbit } from "lucide-react";
import { usePsychicsHref, PSYCHICS_SECTION_ID } from "@/lib/psychics-link";
import { useScrollToPsychics } from "./use-scroll-to-psychics";
import { useFeaturedAdvisors } from "@/lib/use-featured-advisors";
import { FEATURED_COUNT, FeaturedSelection } from "./featured-advisors";
import { TrustpilotReviewCollector } from "@/components/reviews/trustpilot-review-collector";
import { Action, Clients, Stats, TarotFan } from "./marketing";
import { BirthSentence } from "./birth-sentence";
import Link from "next/link";
import { Button } from "@/components/ui/button";
import Image from "next/image";

export default function Home() {
  const { text, locale } = useI18n();
  useScrollToPsychics();
  const href = usePsychicsHref();
  const featured = useFeaturedAdvisors(FEATURED_COUNT, true);
  const online = featured.data?.items.filter((a) => a.status === "online") ?? [];
  const steps = [
    [
      text("Share Your Details"),
      text(
        "Create your account and add your date of birth and, if you like, your birth time and place for your natal chart.",
      ),
    ],
    [
      text("Choose an Advisor"),
      text(
        "Browse our advisors, read their profiles and the ratings left by other clients, and pick the one who feels right.",
      ),
    ],
    [text("Start a Chat"), text("Connect through a private 1-on-1 chat for a reading in real time.")],
    [
      text("Keep Exploring"),
      text("Use our free calculators to revisit your natal chart and your numbers whenever you like."),
    ],
  ];
  return (
    <div className="marketing figma-content" data-node-id="1564:34342">
      <section className="mk-section mk-hero figma-section">
        <div className="mk-inner">
          <div>
            <p className="mk-label">✦ {text("Private Live Readings")}</p>
            <h1>
              {text("Grounded wisdom.")}
              <br />
              {text("Personalized guidance.")}
            </h1>
            <p>
              <strong>{text("STARYIELD")}</strong>{" "}
              {text(
                "is a space for spiritual self-discovery, with personalized tools and live readings from intuitive advisors. Whether you are curious, reflecting or simply looking for a fresh perspective, you can chat privately with an advisor. Readings are offered for entertainment purposes only.",
              )}
            </p>
            <div className="mk-actions">
              <Button asChild variant="primary" size="l">
                <Link href={href}>{text("Explore Advisors")}</Link>
              </Button>
              <Action href="#your-stars" outlined>
                {text("Get my free chart")}
              </Action>
            </div>
          </div>
          <TarotFan />
          {online.length > 0 && (
            <div className="mk-online">
              <span>
                {online.map(
                  (a) =>
                    a.image_url && (
                      <Image key={a.slug} alt="" unoptimized src={a.image_url} height={42} width={42} />
                    ),
                )}
              </span>
              <span>
                <strong>{new Intl.ListFormat(locale).format(online.map((a) => a.name))}</strong>
                <br />
                {text("Online now")}
              </span>
            </div>
          )}
        </div>
      </section>
      <section className="mk-section mk-sage figma-section" id={PSYCHICS_SECTION_ID}>
        <div className="mk-inner">
          <p className="mk-label">{text("Our Advisors")}</p>
          <h2 id="psychics-heading" tabIndex={-1}>
            {text("Psychic readings built around your journey")}
          </h2>
          <p className="mk-intro">
            {text(
              "Meet our advisors and choose one for a private, real-time 1-on-1 chat reading. Readings are offered for entertainment purposes only.",
            )}
          </p>
          <FeaturedSelection featured={featured} />
        </div>
      </section>
      <BirthSentence />
      <section className="mk-section mk-paper mk-overview figma-section">
        <div className="mk-inner">
          <div className="mk-path">
            <h3>{text("Your Reading Path")}</h3>
            <p>
              <Compass aria-hidden />
              {text("Share what is on your mind")}
            </p>
            <p>
              <MessageCircle aria-hidden />
              {text("Chat with an advisor")}
            </p>
            <p>
              <Orbit aria-hidden />
              {text("Come back whenever you like")}
            </p>
          </div>
          <div>
            <p className="mk-label">{text("Your Journey")}</p>
            <h2>{text("Readings built around your personal journey")}</h2>
            <p>
              {text(
                "Everyone's path to self-discovery is unique. Staryield brings tarot, astrology and numerology together in one calm place, so you can explore at your own pace.",
              )}
            </p>
            <ul>
              {[
                text("Talk through what is on your mind with an advisor."),
                text("Explore the people and relationships in your life."),
                text("Reflect on the cards, the stars and the numbers at your own pace."),
              ].map((v) => (
                <li key={v}>
                  <Check aria-hidden />
                  {v}
                </li>
              ))}
            </ul>
          </div>
        </div>
      </section>
      <section data-name="Container / Reviews" className="mk-section mk-reviews figma-section">
        <div className="mk-inner">
          <Clients featured={featured} single />
          <TrustpilotReviewCollector placement="home" />
          <Stats data={featured.data} />
        </div>
      </section>
      <section className="mk-section mk-sage figma-section" data-name="Section / How To Start">
        <div className="mk-inner">
          <p className="mk-label">{text("Getting Started")}</p>
          <h2>{text("Four simple steps")}</h2>
          <ol className="mk-grid mk-steps" data-name="Layout / How To Start / 02">
            {steps.map(([title, body], i) => (
              <li key={title} data-name={`Content Group / 0${i + 1}`}>
                <span className="mk-label">0{i + 1}</span>
                <h3>{title}</h3>
                <p>{body}</p>
              </li>
            ))}
          </ol>
          <Action href="/start" name="Control / Get started">
            {text("Get started")}
          </Action>
        </div>
      </section>
    </div>
  );
}
