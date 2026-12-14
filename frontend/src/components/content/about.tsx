"use client";
import { useI18n } from "@/i18n/i18n-provider";
import Image from "next/image";
import Link from "next/link";
import { useFeaturedAdvisors } from "@/lib/use-featured-advisors";
import { usePsychicsHref } from "@/lib/psychics-link";
import { ErrorState } from "@/components/feedback/error-state";
import { Action, Stats, TarotFan } from "./marketing";

export default function About() {
  const { text, locale } = useI18n();
  const featured = useFeaturedAdvisors(3);
  const href = usePsychicsHref();
  return (
    <div className="marketing figma-content" data-node-id="1564:34424">
      <section className="mk-section mk-hero mk-about figma-section">
        <div className="mk-inner">
          <div>
            <p className="mk-label">✦ {text("About Staryield")}</p>
            <h1>{text("A calm place for the questions you carry")}</h1>
            <p>
              {text(
                "Staryield is your space for spiritual self-discovery, offering personalized tools and guidance to help you feel seen, connected, and confident along the way.",
              )}
            </p>
            <div className="mk-actions">
              <Action href="#advisors">{text("Meet the advisors")}</Action>
              <Action href="/tools" outlined>
                {text("Try a free tool")}
              </Action>
            </div>
          </div>
          <TarotFan />
        </div>
      </section>
      <section className="mk-section mk-mission figma-section">
        <div className="mk-inner">
          <div>
            <p className="mk-label">{text("Our mission")}</p>
            <blockquote>
              {text(
                "“Our mission is to foster self-discovery, spiritual wellness, and genuine connection — in life, love, and within.”",
              )}
            </blockquote>
          </div>
          <div>
            <p>
              {text(
                "Staryield creates a welcoming space for your spiritual journey, offering tools built around you. We strip away the intimidating barriers of traditional esoteric studies, delivering elegant resources that feel intimate and relevant to your modern life.",
              )}
            </p>
            <p>
              {text(
                "We're with you every step of the way, offering insight and guidance whenever you need it — whether you're seeking clarity in life, curious about your future, or simply reflecting.",
              )}
            </p>
            <p>
              {text(
                "Every card pulled, natal chart rendered and chat started is meant to feel personal. Our advisors are independent practitioners who aim to listen with compassion, and we honor your personal truth.",
              )}
            </p>
          </div>
        </div>
      </section>
      <div className="mk-night">
        <Stats data={featured.data} trial />
      </div>
      <section className="mk-section mk-values figma-section" id="advisors">
        <div className="mk-inner">
          <p className="mk-label">{text("OUR ADVISORS")}</p>
          <h2>{text("Compassionate Listening & Spiritual Integrity")}</h2>
          <div className="mk-grid">
            {[
              [
                text("Empathetic Conversations"),
                text("No judgment and no scripts, just a warm, personal conversation."),
              ],
              [
                text("Clear Standards"),
                text(
                  "Advisors agree to our conduct standards, and clients can rate every completed reading.",
                ),
              ],
              [
                text("Your Privacy"),
                text(
                  "We handle your birth details and your chats with care, as described in our Privacy Policy.",
                ),
              ],
            ].map(([title, body]) => (
              <article key={title}>
                <span aria-hidden>✦</span>
                <h3>{title}</h3>
                <p>{body}</p>
              </article>
            ))}
          </div>
          {featured.error && !featured.data && (
            <ErrorState
              error={featured.error}
              onRetry={featured.reload}
              title={text("We couldn't load the advisors.")}
            />
          )}
          <div className="mk-grid mk-people" aria-busy={featured.loading}>
            {featured.data?.items.map((a) => (
              <Link key={a.slug} href={`/${locale}/psychics/${a.slug}`}>
                {a.image_url && <Image unoptimized alt="" src={a.image_url} width={60} height={60} />}
                <div>
                  <h3>{a.name}</h3>
                  <p>{a.headline}</p>
                </div>
              </Link>
            ))}
          </div>
          <Link className="underline inline-block py-4" href={href}>
            {text("Browse advisors")}
          </Link>
        </div>
      </section>
      <section className="mk-section mk-night mk-tail figma-section">
        <div className="mk-inner">
          <div>
            <p className="mk-label">{text("SEEK YOUR ALIGNMENT")}</p>
            <h2>{text("Questions? We’re here to help.")}</h2>
            <p>
              {text(
                "Our support team is available 24/7. Follow our channels for daily transits, zodiac insight and spiritual inspiration.",
              )}
            </p>
          </div>
          <div className="mk-actions">
            <Action href="/start">{text("START TODAY")}</Action>
            <Action href="/faq" outlined>
              {text("Read the FAQ")}
            </Action>
          </div>
        </div>
      </section>
    </div>
  );
}
