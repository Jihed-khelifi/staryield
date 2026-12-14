"use client";
import { useI18n } from "@/i18n/i18n-provider";
import { COMPANY } from "@/config/company";
import { TRUSTPILOT_REVIEW_URL } from "@/config/trustpilot";
import { TrustpilotReviewCollector } from "@/components/reviews/trustpilot-review-collector";
import { useFeaturedAdvisors } from "@/lib/use-featured-advisors";
import { formatRating } from "@/lib/format";
import { Action, Clients, Guide } from "./marketing";

export default function Reviews() {
  const { text, locale } = useI18n();
  const featured = useFeaturedAdvisors(3, true);
  const summary = featured.data?.summary;
  const sections = [
    {
      id: "what",
      title: text("What is Staryield?"),
      body: (
        <>
          <p>
            {text(
              "Are you seeking clarity on a relationship, or wondering what direction your life is heading? Maybe you are looking for comfort during a difficult transition.",
            )}
          </p>
          <p>
            {text(
              "What if there was a welcoming space where you could explore fresh perspectives on your past, present, and future?",
            )}
          </p>
          <p>
            {text(
              "With advisors from many backgrounds and specialties, you can chat with a psychic whenever one is online, to reflect on yourself and the people around you.",
            )}
          </p>
          <p>
            {text(
              "If you are looking for a compassionate, nonjudgmental conversation and want to learn more about yourself and others, Staryield may be for you. Our platform connects you with intuitive advisors. Browse the directory to find the one who feels right for your journey.",
            )}
          </p>
        </>
      ),
    },
    {
      id: "facts",
      title: text("Facts about Staryield"),
      body: (
        <>
          <p>
            {text(
              "If you are wondering whether Staryield is right for you, here are a few things worth knowing:",
            )}
          </p>
          <p>{text("• Support is available 24/7. We reply within 1–2 days.")}</p>
          <p>{text("• Readings are offered for entertainment purposes only.")}</p>
          <p>
            {text(
              "• Reviews of Staryield are written by independent users on Trustpilot: read them there, or share your own.",
            )}
          </p>
        </>
      ),
    },
    {
      id: "why",
      title: text("Why choose Staryield?"),
      body: (
        <ul>
          {[
            text("Private 1:1 chat readings"),
            text("Readings about love and relationships"),
            text("Free horoscopes and astrology calculators"),
            text("Clear prices shown before every reading"),
            text("A directory to find an advisor who suits you"),
          ].map((v) => (
            <li key={v}>{v}</li>
          ))}
        </ul>
      ),
    },
    {
      id: "tools",
      title: text("Free Tools"),
      body: (
        <>
          <p>{text("Staryield offers a range of free tools:")}</p>
          <ul>
            {[
              text("Natal chart calculator"),
              text("Life Path number calculator"),
              text("Astrology calculator"),
              text("Personal daily horoscopes"),
            ].map((v) => (
              <li key={v}>{v}</li>
            ))}
          </ul>
          <p>
            {text(
              "Each calculator comes with an article that explains how it works and where it comes from.",
            )}
          </p>
        </>
      ),
    },
    {
      id: "features",
      title: text("What you can do"),
      body: (
        <>
          {[
            [
              text("Intuitive Staryield Advisors"),
              text(
                "Advisors with many different specialties, from tarot and astrology to numerology and mediumship.",
              ),
            ],
            [
              text("A Simple Experience"),
              text("Clear pages, readable prices and a chat that works on any screen."),
            ],
            [
              text("Many Reading Themes"),
              text(
                "Readings about love, career and life choices, with tarot, aura readings, astrology, numerology and more, for entertainment purposes only.",
              ),
            ],
            [
              text("Welcome Offers"),
              text(
                "New accounts may receive free chat minutes when they sign up. Offers can change: the current one is always shown on the pricing page.",
              ),
            ],
            [
              text("Live Chat"),
              text(
                "Connect on the go with real-time text readings. For a slower pace, you can also order a custom reading from an advisor.",
              ),
            ],
            [
              text("Find an Advisor"),
              text(
                "Browse the directory, compare specialties and the ratings left by other clients, and choose the advisor who feels right.",
              ),
            ],
          ].map(([label, body]) => (
            <div key={label}>
              <h3>{label}</h3>
              <p>{body}</p>
            </div>
          ))}
        </>
      ),
    },
    {
      id: "company",
      title: text("About the Company"),
      body: (
        <>
          <p>
            {text("Staryield is operated by {value0}, {value1}.", {
              value0: COMPANY.legalName,
              value1: COMPANY.addressLine,
            })}
          </p>
          <p>
            {text(
              "Readings are offered for entertainment purposes only, and we do not certify or verify advisors' abilities. You can write to us at {value0}. Reviews of Staryield are published by independent users on Trustpilot.",
              { value0: COMPANY.supportEmail },
            )}
          </p>
        </>
      ),
    },
    {
      id: "readings",
      title: text("Reading Types"),
      body: (
        <>
          <p>{text("Explore paths tailored to you. Our advisors offer readings such as:")}</p>
          <ul>
            {[
              text("Tarot: reflect on the road ahead and the choices in front of you."),
              text("Psychic readings: a warm, personal conversation with an intuitive advisor."),
              text("Astrology: explore your natal chart and the planetary transits of the moment."),
            ].map((v) => (
              <li key={v}>{v}</li>
            ))}
          </ul>
          <h3>{text("Other Available Modalities:")}</h3>
          <ul>
            {[
              text("Numerology"),
              text("Clairvoyance"),
              text("Occult Reading"),
              text("Angel Reading"),
              text("Spirituality"),
              text("Mediumship"),
              text("Runes"),
              text("Pendulum"),
              text("Past Life"),
              text("Aura"),
            ].map((v) => (
              <li key={v}>{v}</li>
            ))}
          </ul>
        </>
      ),
    },
  ];
  return (
    <div className="marketing figma-content" data-node-id="1564:34543">
      <section className="mk-section mk-review-top figma-section">
        <div className="mk-inner">
          <div>
            <p className="mk-label">✦ {text("Client reviews")}</p>
            <h1>{text("Staryield reviews")}</h1>
            <p>{text("Read what people say about Staryield, or share your own experience.")}</p>
            <div className="mk-actions">
              <Action href="/start">{text("Start First Reading")}</Action>
              <a
                className="mk-outline"
                href={TRUSTPILOT_REVIEW_URL}
                target="_blank"
                rel="noopener noreferrer"
              >
                {text("Reviews on Trustpilot")}
              </a>
            </div>
          </div>
          {summary && summary.reviews > 0 && (
            <aside className="mk-night">
              <span className="mk-label">{text("Advisor ratings")}</span>
              <strong>{formatRating(summary.average_rating, locale)} ★</strong>
              <p>{text("{value0} reviews", { value0: summary.reviews.toLocaleString(locale) })}</p>
            </aside>
          )}
        </div>
      </section>
      <section className="mk-section mk-clients figma-section">
        <div className="mk-inner">
          <h2>{text(featured.data?.reviews?.length ? "Latest from clients" : "Reviews on Trustpilot")}</h2>
          <Clients featured={featured} />
          <TrustpilotReviewCollector placement="reviews" />
        </div>
      </section>
      <Guide sections={sections} />
      <section className="mk-section mk-sage mk-tail figma-section">
        <div className="mk-inner">
          <h2>{text("Still deciding?")}</h2>
          <Action href="/start">{text("Start your first reading")}</Action>
        </div>
      </section>
    </div>
  );
}
