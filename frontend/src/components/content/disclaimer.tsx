"use client";
import { useI18n } from "@/i18n/i18n-provider";
/* Figma 796:2285 — reusable responsive content regions. */
/* eslint-disable @next/next/no-img-element */
const assetPathPrefix = "https://assets.staryield.net/assets/figma";
const imgMediaDisclaimer = `${assetPathPrefix}/fb9ee.jpg`;
const imgInstanceStar = `${assetPathPrefix}/989c1.png`;
const imgDividerHorizontal = `${assetPathPrefix}/27235.svg`;
const imgDividerHorizontal1 = `${assetPathPrefix}/ea213.svg`;
export default function ScreenDesktopLegalDisclaimer() {
  const { text } = useI18n();
  /* Free calculators, guide pages, shared result images and informational
     messages (growth release). Each clause has a stable anchor, e.g.
     /en/disclaimer#zodiac-compatibility; keep the ids when the copy changes. */
  const freeToolClauses = [
    { id: "reader-quiz", label: text("Reader matching quiz."), body: text("Your free preview combines astrology and numerology with prompts for reflection. Matches depend on reader availability and listed skills. Neither the preview nor a match guarantees an outcome or replaces professional advice.") },
    {
      id: "tarot-reading",
      label: text("Free tarot reading."),
      body: text(
        "Your browser shuffles 78 cards at random. Your question stays on this page. A reading cannot predict what will happen. No credits are spent.",
      ),
    },
    {
      id: "natal-chart",
      label: text("Natal chart."),
      body: text(
        "Our natal chart calculator shows the full chart free of charge: the wheel, the planets, the houses, the aspects and their interpretations. The positions are calculated by our own software from the birth date, time and place you enter. The rising sign and the houses need both a birth time and a birthplace, and without a birth time some placements, such as the Moon’s sign, may be uncertain. Another house system or another website may give different results. The interpretations describe what Western astrology traditionally associates with each placement. They are symbolic: they are not statements of fact about you, and they do not predict events.",
      ),
    },
    {
      id: "tarot-birth-cards",
      label: text("Tarot birth cards."),
      body: text(
        "Our tarot birth card calculator and pages use the method described by the tarot author Mary K. Greer: the numbers of a birth date are added together to point to one, two or three of the 22 Major Arcana cards (the personality card, the soul card and, for some dates, a card in between; when there is only one, it is both), numbered as in the Rider–Waite–Smith deck and presented with their Golden Dawn attributions. The result depends on the birth date alone. A birth card is a symbol for reflection: it tells you what this tradition associates with a card, not who you are or what will happen to you.",
      ),
    },
    {
      id: "life-path-numbers",
      label: text("Life path numbers."),
      body: text(
        "Our life path number calculator and pages follow Pythagorean numerology, which reduces a birth date to a number from 1 to 9 or to one of the master numbers 11, 22 and 33. The traits, strengths, challenges and traditionally compatible numbers we describe are what this tradition associates with each number. They are symbolic and are not an assessment of your personality, abilities or future.",
      ),
    },
    {
      id: "zodiac-compatibility",
      label: text("Zodiac compatibility."),
      body: `${text(
        "Our zodiac compatibility pages and calculator compare two sun signs only. The love, friendship and work scores they show are produced by a fixed rule from the angle between the two signs, their elements, their modalities and their ruling planets, so the same two signs always get the same scores. They are a traditional-astrology heuristic, not a measurement: they are not based on data about real couples, and they cannot tell whether a romantic relationship, a friendship or a working relationship will work. They are not relationship advice, and decisions about your relationships are yours alone.",
      )} ${text("In My Space, we compare the sun sign from your horoscope with the sign you select.")}`,
    },
    {
      id: "sharing-results-and-invitations",
      label: text("Sharing results and invitations."),
      body: text(
        "You can save or share the result of our natal chart, life path number, zodiac sign and tarot birth card calculators as an image. The image shows a result our software worked out from the birth details entered; it is not a prediction, a reading by an advisor or advice, and like the result itself it is for entertainment purposes only. When you share an image or your invite link, you are responsible for what you write and post with it, and you must not promise predictions or outcomes or make other misleading claims about Staryield. We are not responsible for what users write or post when they share an image or a link. Inviting friends and earning free minutes do not change the nature of readings, which remain for entertainment purposes only.",
      ),
    },
    {
      id: "informational-messages",
      label: text("Informational messages."),
      body: text(
        "Some of our messages and notifications are informational: for example, they say how many advisors are online now, that an advisor you are waiting for is online, that you have free minutes to use or that your daily horoscope is ready. Figures and statuses in these messages describe the moment the message was sent. Advisors can go offline or start another reading, and your balance and our offers can change before you read it, so a message does not guarantee that an advisor will be available or that an offer will still apply. These messages are not readings or predictions.",
      ),
    },
  ];
  /* Creators, partners and affiliate disclosure (creator program, 2026-12-06). Each clause has a stable anchor, e.g.
     /en/disclaimer#affiliate-disclosure; keep the ids when the copy changes. */
  const creatorClauses = [
    {
      id: "independent-creators",
      label: text("Independent creators."),
      body: text(
        "Creators are independent third parties. They are not employees, agents, advisors or representatives of the Company, and they cannot speak for us or bind us. Staryield pays creators a commission on purchases of Credits made by people who joined through them, and may give them complimentary reading time.",
      ),
    },
    {
      id: "affiliate-disclosure",
      label: text("Affiliate disclosure."),
      body: text(
        "When a creator promotes Staryield with a link or a code, the creator is paid when people sign up and buy through it. Creators must disclose this clearly, for example with “#ad” or the platform’s paid-partnership label. If a post does not disclose it, please tell us through our support center. A creator’s commission does not change the price you pay for Credits.",
      ),
    },
    {
      id: "creator-statements",
      label: text("Statements, testimonials and content."),
      body: text(
        "What a creator says, shows or posts, including testimonials, reviews, ratings and any claim about readings, advisors, prices or offers, is the creator’s own. We do not write or approve it unless we say so ourselves, and it is not a statement of the Company. A creator’s personal experience is not typical, and it is not a prediction or a promise that you will have the same experience.",
      ),
    },
    {
      id: "readings-unchanged",
      label: text("Readings remain entertainment."),
      body: text(
        "Whatever a creator says, readings and calculators on Staryield remain for entertainment purposes only. They are not predictions and not professional advice of any kind, including medical, psychological, legal or financial advice.",
      ),
    },
    {
      id: "partner-readings",
      label: text("Partner readings."),
      body: text(
        "Creators may receive complimentary readings from selected advisors so that they can try the Service. These are not purchases, they are given on the same entertainment-only basis, and a creator who has had one is not endorsed by us or by the advisor.",
      ),
    },
  ];
  return (
    <div
      className="figma-content flex w-full flex-col items-center bg-cream"
      data-node-id="796:2285"
      data-name="Screen / Desktop / Legal / Disclaimer"
    >
      <section
        className="content-stretch flex flex-col gap-[16px] items-center pb-[40px] pt-[80px] px-6 md:px-10 lg:px-20 relative shrink-0 w-full figma-section"
        data-node-id="796:2316"
        data-name="Section / Hero"
      >
        <div
          className="content-stretch flex items-center relative shrink-0"
          data-node-id="796:2317"
          data-name="Badge / STARYIELD PLATFORM POLICY"
        >
          <p
            className="[word-break:break-word] font-serif font-semibold leading-[normal] relative shrink-0 text-[#c29a3d] text-[14px] tracking-[1.4px] uppercase whitespace-nowrap"
            data-node-id="796:2320"
          >
            {text("STARYIELD PLATFORM POLICY ")}
          </p>
        </div>
        <h1
          className="[word-break:break-word] font-display leading-[1.2] not-italic relative shrink-0 text-theme-text text-[48px] text-center whitespace-nowrap"
          data-node-id="796:2321"
        >
          {text("Full Disclaimer ")}
        </h1>
        <div
          className="h-0 relative shrink-0 w-[120px]"
          data-node-id="796:2322"
          data-name="Divider / Horizontal"
        >
          <div className="absolute inset-[-2px_0_0_0]">
            <img
              alt=""
              className="block max-w-none size-full"
              src={imgDividerHorizontal}
            />
          </div>
        </div>
      </section>
      <div
        className="bg-theme-bg content-stretch flex flex-col items-center pb-[100px] pt-[20px] px-[120px] relative shrink-0 w-full"
        data-node-id="796:2323"
        data-name="Container / Legal Content Container"
      >
        <div
          className="border border-theme-accent border-solid content-stretch drop-shadow-[0px_12px_16px_rgba(0,0,0,0.04)] flex flex-col gap-[28px] min-h-[1440px] items-start pb-[48px] pt-[81px] px-[48px] relative rounded-[12px] shrink-0 w-[1000px]"
          data-node-id="796:2324"
          data-name="Media / Legal Content Container"
        >
          <div
            aria-hidden
            className="absolute inset-0 pointer-events-none rounded-[12px]"
          >
            <div className="absolute bg-[var(--sy-theme-bg)] inset-0 rounded-[12px]" />
            <img
              alt=""
              className="absolute max-w-none mix-blend-overlay object-cover rounded-[12px] size-full"
              src={imgMediaDisclaimer}
            />
          </div>
          <p
            className="[word-break:break-word] font-serif font-semibold leading-[1.6] relative shrink-0 text-theme-text text-[18px] w-full"
            data-node-id="796:2325"
          >
            {text(
              `THIS FULL DISCLAIMER ("DISCLAIMER") IS AN INTEGRAL PART OF, AND IS INCORPORATED BY REFERENCE INTO, THE COMPANY'S TERMS OF USE ("TERMS"). BY ACCESSING OR USING THE SERVICES, OR CLICKING “I AGREE”, CHECKING A BOX, OR USING ANY OTHER AFFIRMATIVE ACCEPTANCE MECHANISM PRESENTED THROUGH THE SERVICE, OR OTHERWISE MANIFESTING ASSENT YOU AGREE TO BE BOUND BY BOTH THIS DISCLAIMER AND THE TERMS. IN THE EVENT OF ANY CONFLICT OR INCONSISTENCY BETWEEN THIS DISCLAIMER AND THE TERMS, THE PROVISIONS OF THIS DISCLAIMER SHALL PREVAIL TO THE EXTENT OF SUCH CONFLICT. CAPITALIZED TERMS USED BUT NOT DEFINED IN THIS DISCLAIMER SHALL HAVE THE MEANINGS ASCRIBED TO THEM IN THE TERMS.`,
            )}
          </p>
          <div
            className="h-0 relative shrink-0 w-full"
            data-node-id="796:2326"
            data-name="Divider / Horizontal"
          >
            <div className="absolute inset-[-1px_0_0_0]">
              <img
                alt=""
                className="block max-w-none size-full"
                src={imgDividerHorizontal1}
              />
            </div>
          </div>
          <p
            className="[word-break:break-word] font-serif font-light leading-[1.6] relative shrink-0 text-theme-text text-[17px] w-full"
            data-node-id="796:2327"
          >
            {text(
              `You must be at least eighteen (18) years old or otherwise capable of entering into a binding contract under applicable law to use the Company's Services.`,
            )}
          </p>
          <p
            className="[word-break:break-word] font-serif font-light leading-[0] relative shrink-0 text-theme-text text-[17px] w-full"
            data-node-id="796:2328"
          >
            <span className="leading-[1.6]">
              {text(`The Company's Services are provided for`)}
            </span>
            <span className="font-serif font-medium leading-[1.6]">
              {text(` entertainment purposes only`)}
            </span>
            <span className="leading-[1.6]">
              {text(
                `. Any information provided within the Services or in any report or reading is not scientific and `,
              )}
            </span>
            <span className="font-serif font-medium leading-[1.6]">
              {text("should not be treated as fact ")}
            </span>
            <span className="leading-[1.6]">
              {text(
                ". STARYIELD’s Company Services do not constitute, and should not be used as a substitute for, or construed and relied upon as, professional advice of any kind, including, without limitation, psychological, medical, legal, financial, or any other form of regulated professional advice. If you are experiencing a personal crisis or require professional assistance, we strongly encourage you to seek help from a qualified professional in the relevant field. ",
              )}
            </span>
          </p>
          <p
            className="[word-break:break-word] font-serif font-light leading-[1.6] relative shrink-0 text-theme-text text-[17px] w-full"
            data-node-id="796:2329"
          >
            {text(
              "You are solely responsible for selecting an advisor (psychic) and determining whether that advisor has the right qualifications and experience for your needs. We do not represent or warrant that any advisor (psychic) you select is licensed or qualified to provide the information or advice you seek, and you are encouraged to exercise your own judgment when selecting and engaging with an advisor (psychic). Certain expertise categories and specialty designations displayed on this platform are based solely on self-reported information provided directly by the respective advisors (psychics). The Company does not independently verify, endorse, or guarantee the accuracy or validity of such self-identified information. ",
            )}
          </p>
          <p
            className="[word-break:break-word] font-serif font-light leading-[1.6] relative shrink-0 text-theme-text text-[17px] w-full"
            data-node-id="796:2330"
          >
            {text(
              "Advisors (psychics) are not employees of the Company. Some advisors (psychics) may use professional stage names and/or illustrative images instead of a legal name or personal photograph. The Company is not responsible for the truth, accuracy, completeness, safety, timeliness, quality, appropriateness, legality, or applicability of anything said, depicted, or written by users or advisors (psychics), including, without limitation, any information contained in advisors’ readings. Although the Company may take inherently necessary actions to ensure quality of the services, investigate user complaints, or prevent fraud, abuse, or harmful behavior on the platform, you and the advisor (psychic) are solely responsible for your conversations and communications. ",
            )}
          </p>
          <p
            className="[word-break:break-word] font-serif font-light leading-[1.6] relative shrink-0 text-theme-text text-[17px] w-full"
            data-node-id="796:2331"
          >
            {text(
              "The Company makes no representations, warranties, or guarantees as to the accuracy, reliability, or outcome of the Services. Any recommendations or insights provided through the Services are intended to empower users to make their own informed decisions and the Company is not responsible for the personal choices or actions a user may take following them or a consultation with the advisor (psychic). The Company expressly disclaims any liability for any actions taken or not taken based on the Services. ",
            )}
          </p>
          <p
            className="[word-break:break-word] font-serif font-light leading-[1.6] relative shrink-0 text-theme-text text-[17px] w-full"
            data-node-id="796:2332"
          >
            {text(
              `The Company's responsibility and liability relating to your use of the Services and your interactions with advisors (psychics) is limited by the terms and conditions of the Terms.`,
            )}
          </p>
          <div
            className="h-0 relative shrink-0 w-full"
            data-name="Divider / Horizontal"
          >
            <div className="absolute inset-[-1px_0_0_0]">
              <img
                alt=""
                className="block max-w-none size-full"
                src={imgDividerHorizontal1}
              />
            </div>
          </div>
          <section
            id="free-tools-shared-results-and-messages"
            aria-labelledby="free-tools-shared-results-and-messages-title"
            className="content-stretch flex flex-col gap-[28px] items-start relative scroll-mt-28 shrink-0 w-full"
            data-name="Section / Free Tools And Messages"
          >
            <h2
              id="free-tools-shared-results-and-messages-title"
              className="[word-break:break-word] font-serif font-semibold leading-[1.6] relative shrink-0 text-theme-text text-[18px] w-full"
            >
              {text("Free Calculators, Guides, Shared Results and Messages")}
            </h2>
            <p className="[word-break:break-word] font-serif font-light leading-[1.6] relative shrink-0 text-theme-text text-[17px] w-full">
              {text(
                "This section applies to our free natal chart, life path number, zodiac sign, tarot birth card and zodiac compatibility calculators, to our guide pages about life path numbers, tarot birth cards and zodiac sign pairings, to the result images you can save and share, and to the informational messages we send you. The rest of this Disclaimer applies to them as well. ",
              )}
              <span className="font-serif font-medium">
                {text(
                  "Like the rest of the Services, they are provided for entertainment purposes only. ",
                )}
              </span>
              {text(
                "They are symbolic or informational, they are not predictions, and nothing in them is medical, psychological, legal, financial, relationship or any other form of professional advice.",
              )}
            </p>
            {freeToolClauses.map((clause) => (
              <p
                key={clause.id}
                id={clause.id}
                className="[word-break:break-word] font-serif font-light leading-[1.6] relative scroll-mt-28 shrink-0 text-theme-text text-[17px] w-full"
              >
                <span className="font-serif font-medium">{clause.label}</span>{" "}
                {clause.body}
              </p>
            ))}
          </section>
          <section
            id="creators-partners-and-affiliate-disclosure"
            aria-labelledby="creators-partners-and-affiliate-disclosure-title"
            className="content-stretch flex flex-col gap-[28px] items-start relative scroll-mt-28 shrink-0 w-full"
            data-name="Section / Creators And Affiliate Disclosure"
          >
            <h2
              id="creators-partners-and-affiliate-disclosure-title"
              className="[word-break:break-word] font-serif font-semibold leading-[1.6] relative shrink-0 text-theme-text text-[18px] w-full"
            >
              {text("Creators, Partners and Affiliate Disclosure")}
            </h2>
            <p className="[word-break:break-word] font-serif font-light leading-[1.6] relative shrink-0 text-theme-text text-[17px] w-full">
              {text(
                "This section applies to independent creators, such as people who publish on social media, who promote Staryield with a personal link or code, and to what they say and post.",
              )}
            </p>
            {creatorClauses.map((clause) => (
              <p
                key={clause.id}
                id={clause.id}
                className="[word-break:break-word] font-serif font-light leading-[1.6] relative scroll-mt-28 shrink-0 text-theme-text text-[17px] w-full"
              >
                <span className="font-serif font-medium">{clause.label}</span>{" "}
                {clause.body}
              </p>
            ))}
          </section>
          <div
            className="content-stretch flex items-start justify-center pt-[12px] relative shrink-0 w-full"
            data-node-id="796:2333"
            data-name="Container / Decorative Divider"
          >
            <div
              className="relative shrink-0 size-[24px]"
              data-node-id="796:2334"
              data-name="Instance / Star"
            >
              <div className="absolute inset-[-4.17%]">
                <img
                  alt=""
                  className="block max-w-none size-full"
                  height="26"
                  src={imgInstanceStar}
                  width="26"
                />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
