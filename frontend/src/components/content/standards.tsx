"use client";
import { useI18n } from "@/i18n/i18n-provider";
import Image from "next/image";
import { Guide } from "./marketing";

export default function Standards() {
  const { text } = useI18n();
  const steps = [
    [
      text("Application & Profile Review"),
      text(
        "Prospective advisors start by completing an application that describes their practice, specializations and areas of focus. Our team reviews each profile before it goes live. We do not certify or verify any advisor's credentials, abilities or predictions.",
      ),
    ],
    [
      text("Ethics & Communication Approach"),
      text(
        "Beyond their practice, we place great emphasis on how advisors engage and create a safe space for clients.",
      ),
      text(
        "We stress to all advisors the critical importance of adhering to our platform and brand guidelines - maintaining clear, empathetic, and adaptive communication, with a deep commitment to compassion and principled conduct.",
      ),
    ],
    [
      text("Practical Session Evaluation"),
      text(
        "We may carry out a hands-on trial session with the candidate that reflects authentic Staryield sessions.",
      ),
      text(
        "The purpose is to demonstrate how the candidate implements our platform, brand, and communication principles during actual client interactions.",
      ),
    ],
  ];
  const sections = [
    {
      id: "process",
      title: text("The Importance of This Process"),
      body: (
        <>
          <p>
            {text(
              "We hold that users are entitled to guidance that is considerate, dignified, and emotionally safe. The benchmarks established during the initial advisor review are maintained through our ongoing dedication to platform integrity.",
            )}
          </p>
          <p>
            {text(
              "For us, spiritual guidance extends beyond being just a platform feature — it's a core responsibility. We pursue it with openness, accountability, and conscientiousness, striving to cultivate a space where users can participate with assurance and peace of mind.",
            )}
          </p>
          <Image
            unoptimized
            alt=""
            src="https://assets.staryield.net/assets/marketing/advisor-guidelines-28a2aea00a.png"
            width={600}
            height={450}
          />
        </>
      ),
    },
    {
      id: "ethics",
      title: text("Defining Ethical & Platform Guidelines"),
      body: (
        <>
          <p>
            {text(
              "At Staryield, our commitment to safety is an ongoing journey. We acknowledge that spiritual guidance can be deeply sensitive and intimate, which is precisely why we handle quality, ethics, and user protection with persistent diligence and care.",
            )}
          </p>
          <p>
            {text(
              "We have established a comprehensive framework built to uphold honesty, ethical practice, and a secure, respectful experience throughout the platform.",
            )}
          </p>
        </>
      ),
    },
    {
      id: "conduct",
      title: text("Advisor Code of Conduct"),
      body: (
        <p>
          {text(
            "Every advisor acknowledges and accepts our foundational ethical and platform principles. They set out what we expect of advisors: safety, integrity and respectful conduct.",
          )}
        </p>
      ),
    },
    {
      id: "growth",
      title: text("Continuous Growth & Development"),
      body: (
        <p>
          {text(
            "Advisors on Staryield have access to resources designed to support their growth as practitioners and keep them aligned with our platform expectations. We are convinced that continuous learning benefits everyone, and we're dedicated to sustaining an environment where advisors can do their best work.",
          )}
        </p>
      ),
    },
    {
      id: "autonomy",
      title: text("Recognizing Advisor Autonomy"),
      body: (
        <>
          <p>
            {text(
              "Advisors on Staryield operate as independent practitioners, not as Staryield employees. They contribute their unique backgrounds, experience and methods of spiritual guidance, and may adopt stage names or representative imagery as part of their practice.",
            )}
          </p>
          <p>
            {text(
              "Although we establish firm standards and review every advisor prior to platform access, the decision of which advisor to consult remains entirely yours. We encourage you to browse advisor profiles, review feedback, and rely on your own intuition when selecting an advisor for your spiritual path.",
            )}
          </p>
          <p>{text("Finding the right match is a deeply personal choice — and it's yours to make.")}</p>
        </>
      ),
    },
    {
      id: "privacy",
      title: text("Ratings, Privacy & Fair Play"),
      body: (
        <>
          <p>
            {text(
              "Clients can rate an advisor once per completed reading. Advisors may not rate themselves, offer credits, discounts or extra time in exchange for ratings, or pressure clients to change a rating. We moderate ratings that contain personal information, offensive language or content unrelated to the reading, and we investigate patterns that suggest manipulation.",
            )}
          </p>
          <p>
            {text(
              "Advisors see only a limited client card — first name, country, age, astrological details and reading history — and must never ask clients for contact details, payment information, identity documents or private photos of other people, nor try to continue readings outside Staryield. Photos shared in a chat stay between the client and the advisor.",
            )}
          </p>
        </>
      ),
    },
  ];
  return (
    <div className="marketing figma-content" data-node-id="1564:34610">
      <section className="mk-section mk-hero mk-standards figma-section">
        <div className="mk-inner">
          <div>
            <p className="mk-label">✦ {text("PLATFORM INTEGRITY PROTOCOL")}</p>
            <h1>
              {text("About Spiritual")} {text("Advisors on Staryield")}
            </h1>
            <p>
              {text(
                "At Staryield, we recognize that spiritual guidance is deeply personal and carries real significance. That's why we take advisor selection seriously — with care, accountability, and transparent standards.",
              )}
            </p>
            <p>
              {text(
                "Each advisor on our platform completes an application and a review before joining. Beyond that, we're committed to fostering a supportive space that centers ethical behavior, mindful communication and respect.",
              )}
            </p>
          </div>
          <Image
            unoptimized
            alt=""
            src="https://assets.staryield.net/assets/marketing/private-consultation-410c22a97d.png"
            width={560}
            height={420}
            loading="eager"
          />
        </div>
      </section>
      <section className="mk-section mk-night mk-process figma-section">
        <div className="mk-inner">
          <h2>{text("How we review advisors")}</h2>
          <p>{text("Three steps before an advisor joins")}</p>
          <ol className="mk-grid">
            {steps.map(([title, ...paragraphs], i) => (
              <li key={title}>
                <span className="mk-number">0{i + 1}</span>
                <h3>{title}</h3>
                {paragraphs.map((v) => (
                  <p key={v}>{v}</p>
                ))}
              </li>
            ))}
          </ol>
        </div>
      </section>
      <Guide sections={sections} />
    </div>
  );
}
