// Written by hand (docs/creator-program.md §12).
// Keep section and block ids identical across locales (npm run test:content).
import type { LegalDocumentContent } from "@/content/legal/types";

const content: LegalDocumentContent = {
  "meta": {
    "version": "2026-12-06",
    "effective": "2026-12-06",
    "lastUpdated": "2026-12-06",
    "badge": "STARYIELD CREATOR PROGRAM",
    "title": "Creator Program Agreement"
  },
  "labels": {
    "toc": "Table of contents",
    "effective": "Effective as of",
    "lastUpdated": "Last updated",
    "backToTop": "Back to top"
  },
  "intro": [
    {
      "type": "p",
      "text": "This Creator Program Agreement (the “Agreement”) is between Staryield Media LLC, a Wyoming limited liability company (address: 30 N Gould St, Ste N, Sheridan, WY 82801, United States) (“Staryield”, “we”, “us” or “our”) and the person who accepts it in the creator portal (“you” or the “creator”). It governs your participation in the Staryield creator program (the “Program”). You accept it online when you activate your invitation, and again whenever we publish a new version that you are asked to accept."
    },
    {
      "type": "h3",
      "id": "key-terms-at-a-glance",
      "title": "KEY TERMS AT A GLANCE"
    },
    {
      "type": "p",
      "text": "These are the default terms. The individually agreed terms shown in your creator portal prevail over them, and the sections below explain each point."
    },
    {
      "type": "table",
      "head": [
        "Term",
        "Default"
      ],
      "rows": [
        [
          "Commission",
          "20 % of net sales"
        ],
        [
          "Attribution window",
          "90 days from the customer’s sign-up (founding partners: 12 months, that is 365 days)"
        ],
        [
          "Cookie",
          "30 days, last click wins; a code overrides it"
        ],
        [
          "Approval",
          "30 days after the customer’s payment"
        ],
        [
          "Milestone bonuses",
          "$500 in approved net sales: $50; $1,500: $150; $5,000: $500 and featured creator status"
        ],
        [
          "Payouts",
          "Monthly, on the 1st; minimum $20 (US) or $50 (international), otherwise the balance rolls over"
        ],
        [
          "Reading credits",
          "60 minutes, personal, no cash value"
        ],
        [
          "Audience bonus",
          "Free minutes added when a customer uses your code (currently 5)"
        ]
      ]
    },
    {
      "type": "p",
      "text": "This Agreement was drafted in English. A translation is provided for your convenience only; if they differ, the English version prevails."
    }
  ],
  "sections": [
    {
      "id": "parties-and-status",
      "n": "1",
      "title": "PARTIES AND INDEPENDENT CONTRACTOR STATUS",
      "blocks": [
        {
          "type": "h3",
          "id": "the-agreement",
          "n": "1.1",
          "title": "The Agreement"
        },
        {
          "type": "p",
          "text": "By accepting, you agree to this Agreement and to the terms shown in your creator portal (your “terms”). The Staryield [Terms of Use](/terms), [Privacy Policy](/privacy), [Refund Policy](/refund-policy) and [Disclaimer](/disclaimer) apply to your own use of the Service, as they do to every client; for matters of the Program, this Agreement prevails over them. The creator brief in your portal gives practical guidance on how to promote Staryield; it explains this Agreement and does not replace it."
        },
        {
          "type": "h3",
          "id": "independent-contractor",
          "n": "1.2",
          "title": "Independent contractor"
        },
        {
          "type": "p",
          "text": "You are an independent contractor. Nothing in this Agreement makes you our employee, agent, partner, joint venturer or legal representative, and you have no authority to speak for us or to bind us. You decide whether, when, where and how you create content, you use your own equipment and you bear your own costs, insurance, social contributions and taxes. We do not guarantee any minimum earnings, any amount of work or that the Program will continue."
        }
      ]
    },
    {
      "id": "enrollment-and-eligibility",
      "n": "2",
      "title": "ENROLLMENT AND ELIGIBILITY",
      "blocks": [
        {
          "type": "h3",
          "id": "eligibility",
          "n": "2.1",
          "title": "Who can take part"
        },
        {
          "type": "p",
          "text": "You may take part only if:"
        },
        {
          "type": "ul",
          "items": [
            "you are at least 18 years old and able to enter into a binding contract;",
            "you were invited by us and accepted the invitation with the email address it was sent to;",
            "you own, or are authorised to control, every social media account you list in the portal, and you promote Staryield only from those accounts;",
            "the information you give us is true, complete and kept up to date; and",
            "taking part does not breach any law, any other agreement, or the rules of the platforms where you post."
          ]
        },
        {
          "type": "h3",
          "id": "founding-and-standard-partners",
          "n": "2.2",
          "title": "Founding partners and standard creators"
        },
        {
          "type": "p",
          "text": "We offer two kinds of participation. A founding partner is one of a limited number of creators we invite first: founding partners have a longer attribution window (12 months instead of 90 days) and a “founding partner” badge in the portal. Every other creator is a standard creator. Your status and the terms that apply to you are shown in your portal. Founding status gives no right to a minimum payment, exclusivity or any benefit that is not written in your terms."
        },
        {
          "type": "h3",
          "id": "acceptance-and-records",
          "n": "2.3",
          "title": "Acceptance and records"
        },
        {
          "type": "p",
          "text": "You accept this Agreement in the portal. As proof of acceptance we record the version you accepted, the date and time, and a keyed hash of your IP address (never the address itself). When we publish a new version, you must accept it in the portal to continue; commissions earned before the new version are not affected ([Section 14](#changes-to-this-agreement))."
        }
      ]
    },
    {
      "id": "links-codes-and-attribution",
      "n": "3",
      "title": "LINKS, CODES AND ATTRIBUTION",
      "blocks": [
        {
          "type": "h3",
          "id": "your-link-and-code",
          "n": "3.1",
          "title": "Your link and your code"
        },
        {
          "type": "p",
          "text": "We give you a personal link on staryield.net (and, if you wish, a separate link for each post) and may give you a personal code. They are personal to you: you may not sell, transfer, lend or share them, or let anyone use them as their own. We own them, and you may use them only to promote Staryield under this Agreement. We may deactivate a link or code that is misused."
        },
        {
          "type": "h3",
          "id": "how-attribution-works",
          "n": "3.2",
          "title": "How attribution works"
        },
        {
          "type": "ol",
          "items": [
            "When someone clicks your link, we record the click (automated link previews are filtered out) and, for a real visitor, set a first-party cookie in the visitor’s browser for 30 days. If the visitor later clicks another creator’s link, that link replaces yours: the last click wins.",
            "A creator code that a customer types when signing up, or before the customer’s first purchase, overrides the cookie.",
            "When the customer creates an account, we link the customer to the creator identified by the code or the cookie. From then on the customer is “attributed” to that creator, from the date of sign-up. The attribution is permanent: it is not changed afterwards, by you, by the customer or by us, except that we may treat it as void in the cases of [Section 3.5](#no-attribution) and [Section 12](#fraud-holds-and-investigations).",
            "Attribution is decided on our records. A view, like, comment or sign-up that our system did not record is not attributed."
          ]
        },
        {
          "type": "h3",
          "id": "attribution-window",
          "n": "3.3",
          "title": "Attribution window"
        },
        {
          "type": "p",
          "text": "You earn commission on an attributed customer’s purchases only during the attribution window: by default 90 days, or 12 months (365 days) for founding partners, counted from the customer’s sign-up, as shown in your terms. The window is set when the customer signs up, using your terms at that date. A purchase completed after the window ends earns no commission."
        },
        {
          "type": "h3",
          "id": "existing-customers",
          "n": "3.4",
          "title": "Existing customers"
        },
        {
          "type": "p",
          "text": "A person who already has a Staryield account can be attributed to you only by entering your code, and only if that person has never completed a purchase. A click on your link never attributes an existing customer."
        },
        {
          "type": "h3",
          "id": "no-attribution",
          "n": "3.5",
          "title": "What is never attributed"
        },
        {
          "type": "p",
          "text": "We never attribute, and you earn nothing on:"
        },
        {
          "type": "ul",
          "items": [
            "your own account, or an account used from your browser, device or network, or that otherwise appears to belong to you or your household;",
            "an account with your own email domain (other than a public email service) or with the same mailbox as yours;",
            "a purchase paid with a payment card that matches one of your own cards;",
            "sign-ups that we reasonably believe were created to earn commission or free minutes; and",
            "new customers while your participation is paused or ended (see [Section 15](#term-and-termination))."
          ]
        },
        {
          "type": "p",
          "text": "Each of these cases may be looked into under [Section 12](#fraud-holds-and-investigations)."
        }
      ]
    },
    {
      "id": "commission",
      "n": "4",
      "title": "COMMISSION",
      "blocks": [
        {
          "type": "h3",
          "id": "rate",
          "n": "4.1",
          "title": "Your rate"
        },
        {
          "type": "p",
          "text": "Your commission is a percentage of the net sales of each purchase made by an attributed customer within the attribution window. The default rate is 20 % of net sales. The individually agreed terms shown in your creator portal prevail over this default: they set your rate, your attribution window, your milestones and your reading credits. The rate that applies to a purchase is the rate in your terms at the time of the customer’s payment."
        },
        {
          "type": "h3",
          "id": "net-sales",
          "n": "4.2",
          "title": "Net sales"
        },
        {
          "type": "p",
          "text": "“Net sales” means what an attributed customer paid in money to Staryield for a purchase of Credits, minus refunds and chargebacks and, if we start to collect them, sales tax, VAT or similar taxes. Our own costs, such as payment processing fees and the payments to advisors, are not deducted."
        },
        {
          "type": "h3",
          "id": "what-earns-commission",
          "n": "4.3",
          "title": "What earns commission"
        },
        {
          "type": "p",
          "text": "Credit packs are one-time purchases: Staryield has no subscriptions or automatic top-ups. Each one-time purchase of a credit pack by an attributed customer within the window earns commission. Readings, custom requests and reveals are paid with Credits, so the commission on the packs already covers them and they earn nothing more. The following never earn commission:"
        },
        {
          "type": "ul",
          "items": [
            "free minutes, welcome offers, bonus minutes from a code, and Credits that we grant by hand;",
            "your reading credits and partner readings ([Section 9](#reading-credits));",
            "memberships or subscriptions, if we ever offer them, unless your terms say otherwise; and",
            "purchases made after the window ends or by a customer who is not attributed to you."
          ]
        },
        {
          "type": "h3",
          "id": "changes-to-your-terms",
          "n": "4.4",
          "title": "Changes to your terms"
        },
        {
          "type": "p",
          "text": "We may change your terms, or the defaults of the Program, for the future by giving you notice in the portal ([Section 14](#changes-to-this-agreement)). A change applies only to purchases paid after it takes effect and to attribution windows of customers who sign up after it takes effect. Changing the defaults of the Program does not by itself change an existing creator’s terms."
        }
      ]
    },
    {
      "id": "approval-reversals-and-clawbacks",
      "n": "5",
      "title": "APPROVAL, REVERSALS AND CLAWBACKS",
      "blocks": [
        {
          "type": "h3",
          "id": "pending-and-approved",
          "n": "5.1",
          "title": "Pending and approved commission"
        },
        {
          "type": "p",
          "text": "A commission is recorded as pending when the customer’s payment succeeds. It becomes approved automatically 30 days after the payment, if the payment has not been refunded or disputed in the meantime. Only approved commission is paid out. The approval period is a setting of the Program and may be changed for the future."
        },
        {
          "type": "h3",
          "id": "reversals",
          "n": "5.2",
          "title": "Reversals"
        },
        {
          "type": "p",
          "text": "If a payment is refunded or disputed while its commission is pending, the commission is reversed and you earn nothing on that payment. If a dispute is won, or a refund fails, the commission is restored."
        },
        {
          "type": "h3",
          "id": "clawbacks",
          "n": "5.3",
          "title": "Clawbacks and negative balances"
        },
        {
          "type": "p",
          "text": "If a payment is refunded or disputed after its commission was approved, or even paid, the commission is deducted from your next payout. If your balance becomes negative, we carry it forward and deduct it from your future commissions. If the Agreement ends while you still owe an amount, you agree to repay it on request. Each milestone bonus is awarded once ([Section 6](#milestone-bonuses)); a later refund lowers your cumulative approved net sales but does not, by itself, cancel a bonus already awarded, unless [Section 12](#fraud-holds-and-investigations) applies."
        }
      ]
    },
    {
      "id": "milestone-bonuses",
      "n": "6",
      "title": "MILESTONE BONUSES",
      "blocks": [
        {
          "type": "p",
          "text": "When the cumulative approved net sales of your attributed customers reach a threshold below, you earn the bonus next to it, once:"
        },
        {
          "type": "table",
          "head": [
            "Cumulative approved net sales",
            "Bonus"
          ],
          "rows": [
            [
              "$500",
              "$50"
            ],
            [
              "$1,500",
              "$150"
            ],
            [
              "$5,000",
              "$500 and featured creator status"
            ]
          ]
        },
        {
          "type": "p",
          "text": "A bonus is approved when it is awarded and is paid with your next payout, under [Section 7](#payouts). Featured creator status means that we may present you among our featured creators; it is at our discretion and gives no other right. The thresholds and bonuses are the defaults; those shown in your terms prevail. We may change them for the future, with notice ([Section 14](#changes-to-this-agreement)); a change does not affect a bonus already awarded."
        }
      ]
    },
    {
      "id": "payouts",
      "n": "7",
      "title": "PAYOUTS",
      "blocks": [
        {
          "type": "h3",
          "id": "payout-schedule",
          "n": "7.1",
          "title": "Schedule and minimums"
        },
        {
          "type": "p",
          "text": "We pay your approved, unpaid balance once a month, on the 1st of the month (Italy time, Europe/Rome). The minimum payout is $20 for creators in the United States and $50 for creators elsewhere; a smaller balance rolls over to the next month."
        },
        {
          "type": "h3",
          "id": "payout-methods",
          "n": "7.2",
          "title": "Methods and fees"
        },
        {
          "type": "p",
          "text": "In the United States we pay by ACH transfer in US dollars to a US bank account. Elsewhere we pay by international wire in the local currency of your bank account; we do not pay in US dollars abroad. We may use another provider, for example PayPal or Wise, if the first is unavailable. Fees and exchange rates of the payment provider and of the intermediary and receiving banks, and currency conversion costs, are yours and may reduce the amount you receive; Staryield charges no fee of its own for a payout."
        },
        {
          "type": "h3",
          "id": "payout-conditions",
          "n": "7.3",
          "title": "Conditions for a payout"
        },
        {
          "type": "p",
          "text": "We make a payout only when all of the following are true: you have accepted this Agreement and are not merely invited; a tax form is on file and approved ([Section 8](#taxes)); your bank details are saved ([Section 7.4](#bank-details)); there is no open fraud flag on your account ([Section 12](#fraud-holds-and-investigations)); and our payment provider is available. If a condition is not met, your balance stays with us and is paid in the first payout after the condition is met; it earns no interest."
        },
        {
          "type": "h3",
          "id": "bank-details",
          "n": "7.4",
          "title": "Your bank details"
        },
        {
          "type": "p",
          "text": "You are responsible for giving accurate, current bank details for an account in your own name, and for keeping them up to date in the portal. We store them encrypted. We are not responsible for a payment sent to the details you gave, or for delays or fees caused by wrong details; a payment returned by the bank is sent again once you correct them."
        }
      ]
    },
    {
      "id": "taxes",
      "n": "8",
      "title": "TAXES",
      "blocks": [
        {
          "type": "p",
          "text": "Before any payout you must give us a tax form: a W-9 if you are a US person, or a W-8BEN if you are not. We cannot pay you until we have received and approved it. You are solely responsible for reporting and paying all taxes on what you earn (income tax, social contributions, VAT, sales tax and any other tax). We do not withhold taxes unless the law requires us to; if it does, we withhold, pay the amount to the tax authority and tell you. Where the law requires it, we report your earnings to tax authorities, for example by sending Form 1099 to US creators whose earnings reach the reporting threshold. Amounts in this Agreement are in US dollars and before tax. We keep tax forms for 7 years after the Program ends, as explained in our [Privacy Policy](/privacy#creator-program)."
        }
      ]
    },
    {
      "id": "reading-credits",
      "n": "9",
      "title": "READING CREDITS",
      "blocks": [
        {
          "type": "p",
          "text": "When you accept your invitation, we give your Staryield client account 60 minutes of reading credits (or the number in your terms), one time, so that you can experience the Service. They are personal and non-transferable, have no cash value, and cannot be refunded or exchanged. You can use them only in partner readings that you book in advance with the advisors we designate for the Program, in the slots offered in the portal. Each minute that starts is counted, and the session ends when the booked time or your remaining minutes run out. Staryield, not you, pays the advisor for a partner reading. Reading credits and partner readings are never sales: they earn no commission and count for no milestone. Unused reading credits end with this Agreement."
        },
        {
          "type": "p",
          "text": "A partner reading is for entertainment purposes only, like every reading. When you talk about one, you must say that it was provided to you free of charge ([Section 10](#content-rules-and-disclosure))."
        }
      ]
    },
    {
      "id": "content-rules-and-disclosure",
      "n": "10",
      "title": "CONTENT RULES AND DISCLOSURE",
      "blocks": [
        {
          "type": "h3",
          "id": "disclosure",
          "n": "10.1",
          "title": "Disclose that you are paid"
        },
        {
          "type": "p",
          "text": "Whenever you promote Staryield you must disclose clearly and conspicuously that you receive a commission, and that you received free reading time if you mention a partner reading. You must follow the Endorsement Guides of the US Federal Trade Commission (16 CFR Part 255) and the equivalent rules where you or your audience are, such as the advertising and unfair commercial practices rules of the United Kingdom and the European Union and their member states. In practice:"
        },
        {
          "type": "ul",
          "items": [
            "use the platform’s paid-partnership or branded-content label where one exists, and also write a plain disclosure in the post itself, such as “#ad” or “paid partnership”, in the language of the post;",
            "place it where it is seen without clicking, at the start of the text or caption, not hidden in your profile, behind a link or among many hashtags;",
            "in video and audio, say it aloud and show it on screen, near the start; and",
            "repeat it on every repost and whenever you mention your link or code again."
          ]
        },
        {
          "type": "p",
          "text": "Examples for each platform are in the creator brief in your portal."
        },
        {
          "type": "h3",
          "id": "claims",
          "n": "10.2",
          "title": "What you may not claim"
        },
        {
          "type": "p",
          "text": "You must be truthful and say only what you honestly think. You may not claim or suggest that:"
        },
        {
          "type": "ul",
          "items": [
            "readings predict the future, are accurate or are guaranteed;",
            "readings can diagnose, treat or cure any condition, or give any health, medical, psychological, legal, financial, investment or relationship outcome;",
            "Staryield or its advisors are licensed professionals in any of those fields;",
            "your results, or anyone’s, are typical, or that people will earn money through the Program;",
            "prices, free minutes or offers are anything other than what Staryield shows on its Service; or",
            "you are an employee, advisor or representative of Staryield, or that Staryield has approved your content."
          ]
        },
        {
          "type": "h3",
          "id": "prohibited-conduct",
          "n": "10.3",
          "title": "Prohibited conduct"
        },
        {
          "type": "p",
          "text": "You may not:"
        },
        {
          "type": "ul",
          "items": [
            "direct your promotion at people under 18, or promote Staryield on a channel whose audience is mainly under 18;",
            "send spam: unsolicited or bulk messages, comment spam, or use bots or automated tools to promote Staryield;",
            "buy paid search or social advertising on Staryield’s name, brand or misspellings of them, or use our name in a domain name or handle;",
            "post your link or code on coupon, deal, voucher or cashback websites, or let others do so;",
            "refer yourself, or create or use accounts to earn commission or free minutes;",
            "offer or give anything of value in return for a sign-up or a purchase, including giveaways conditional on signing up;",
            "publish content that is illegal, misleading, hateful, sexually explicit or harmful, or that infringes the rights of others, together with our name or brand; or",
            "ask customers for their personal data, or try to find out who signed up through you."
          ]
        },
        {
          "type": "h3",
          "id": "your-content",
          "n": "10.4",
          "title": "Your content and responsibility"
        },
        {
          "type": "p",
          "text": "You are solely responsible for your content and for complying with the law and with the rules of each platform you use, including its rules on branded content and affiliate links. We do not approve your content in advance. If we ask you to correct or remove content that breaks this Agreement, you will do so promptly."
        }
      ]
    },
    {
      "id": "brand-license",
      "n": "11",
      "title": "BRAND LICENSE",
      "blocks": [
        {
          "type": "p",
          "text": "While this Agreement is in force, we grant you a limited, non-exclusive, non-transferable and revocable licence to use the Staryield name and logo and the creative material we provide in the portal, only to promote Staryield under this Agreement and the brand rules in the portal. You may not alter them, combine them with other marks, or register or use confusingly similar names, handles or domain names, and you may not use them in a way that suggests that we endorse anything other than Staryield. All goodwill belongs to us. We may revoke the licence at any time by notice; you then stop using the material in new content at once and remove it from existing content within a reasonable time. Your own content remains yours."
        }
      ]
    },
    {
      "id": "fraud-holds-and-investigations",
      "n": "12",
      "title": "FRAUD HOLDS AND INVESTIGATIONS",
      "blocks": [
        {
          "type": "p",
          "text": "We monitor the Program for abuse: self-referral; free-minute farming (many sign-ups from one device or network that use free minutes and never pay); spikes of refunds or chargebacks; codes leaked to coupon sites; and other concerns raised by our team. Any flag on your account holds your payouts while we investigate. If the flag is cleared, the held balance remains yours and is paid in the next payout. We may ask you for information, and you agree to cooperate. We tell you the reason for a hold when we can do so without weakening our checks, and you can reply to [partners@staryield.net](mailto:partners@staryield.net)."
        },
        {
          "type": "p",
          "text": "Sign-ups that look suspicious may be left out of your figures, and their bonus minutes and commissions may be withheld, reversed or voided. If we confirm fraud or a serious breach, we may reverse commissions and bonuses, forfeit your unpaid balance ([Section 15](#term-and-termination)), suspend or end your participation and recover amounts already paid. We never delete the data about a flagged account or an investigation, and we may share it with payment providers, authorities and courts where needed."
        }
      ]
    },
    {
      "id": "data-protection",
      "n": "13",
      "title": "DATA PROTECTION",
      "blocks": [
        {
          "type": "p",
          "text": "Each of us is an independent controller of the personal data it handles. We are the controller of your own data (identity, social media accounts, payout details, tax forms, record of your acceptance and your performance figures), as described in our [Privacy Policy](/privacy#creator-program). You are the controller of any data you collect from your own audience."
        },
        {
          "type": "p",
          "text": "We give you no personal data about customers who joined through you: you see only counts and totals. You must not try to identify them, ask them to reveal their account, or ask us for their data. If personal data about a customer ever reaches you by mistake, tell us and delete it. You may not place cookies, pixels or other tracking on our behalf, and you are responsible for your own cookie and privacy compliance on your own channels. You can ask for access to your data or its erasure as described in the Privacy Policy; erasure ends your participation ([Section 15](#term-and-termination))."
        }
      ]
    },
    {
      "id": "changes-to-this-agreement",
      "n": "14",
      "title": "CHANGES TO THIS AGREEMENT",
      "blocks": [
        {
          "type": "p",
          "text": "We may update this Agreement, the defaults of the Program and your terms. We give you notice in the portal and by email, at least 30 days before a change that reduces what you can earn or adds to your obligations takes effect, unless a shorter period is required by law, by a payment provider or to prevent fraud. A change applies only to the future: to purchases paid, attribution windows that start and bonuses awarded after it takes effect. Commissions already approved are not affected. Each version carries a date, which is its version number, and we keep your acceptance of it. If you do not agree to a change, you may end your participation before it takes effect ([Section 15](#term-and-termination)); if you continue to take part or accept the new version in the portal, you agree to it."
        }
      ]
    },
    {
      "id": "term-and-termination",
      "n": "15",
      "title": "TERM AND TERMINATION",
      "blocks": [
        {
          "type": "h3",
          "id": "term",
          "n": "15.1",
          "title": "Term, pause and end"
        },
        {
          "type": "p",
          "text": "This Agreement starts when you accept it and continues until it ends. You can pause or end your participation at any time by writing to [partners@staryield.net](mailto:partners@staryield.net) or in the portal. We may pause or end your participation for convenience, with notice, or at once for a breach of this Agreement, fraud or conduct that harms our reputation."
        },
        {
          "type": "h3",
          "id": "effect-of-pause-and-end",
          "n": "15.2",
          "title": "Effect of a pause or an end"
        },
        {
          "type": "p",
          "text": "While your participation is paused, no new customers are attributed to you, but attribution windows that are already running keep earning commission, and you can be paid. When it has ended, you earn nothing on new purchases and nothing new is attributed to you; we deactivate your links and codes, your brand licence and reading credits end, and you stop promoting Staryield."
        },
        {
          "type": "h3",
          "id": "balances-after-the-end",
          "n": "15.3",
          "title": "Balances after the end"
        },
        {
          "type": "p",
          "text": "Balances due remain payable. Commissions and bonuses that you earned before the end are approved and paid under [Section 5](#approval-reversals-and-clawbacks) and [Section 7](#payouts), with the same minimum and conditions, and refunds and chargebacks are still deducted. The exception is an end for fraud or a serious breach ([Section 12](#fraud-holds-and-investigations)), where we may forfeit unpaid balances."
        },
        {
          "type": "h3",
          "id": "survival",
          "n": "15.4",
          "title": "What continues"
        },
        {
          "type": "p",
          "text": "Sections 3.2 to 3.5 (as to existing attributions), 5, 8, 10, 12, 13, 16, 17 and 18 continue after the Agreement ends."
        }
      ]
    },
    {
      "id": "liability-and-indemnity",
      "n": "16",
      "title": "LIABILITY AND INDEMNITY",
      "blocks": [
        {
          "type": "h3",
          "id": "no-guarantees",
          "n": "16.1",
          "title": "No guarantees"
        },
        {
          "type": "p",
          "text": "The Program, the portal, the links and the Service are provided “as is” and “as available”. We do not guarantee any earnings, traffic or purchases, or that the Program, a link, a code or the portal will be uninterrupted or error-free, or that your attribution records will be complete; our records decide."
        },
        {
          "type": "h3",
          "id": "limitation-of-liability",
          "n": "16.2",
          "title": "Limitation of liability"
        },
        {
          "type": "p",
          "text": "TO THE FULLEST EXTENT PERMITTED BY LAW, OUR TOTAL LIABILITY TO YOU ARISING OUT OF OR RELATED TO THIS AGREEMENT IS LIMITED TO THE COMMISSIONS AND BONUSES PAID OR PAYABLE TO YOU IN THE 12 MONTHS BEFORE THE EVENT GIVING RISE TO THE CLAIM, AND WE ARE NOT LIABLE FOR INDIRECT, INCIDENTAL, SPECIAL, CONSEQUENTIAL OR PUNITIVE DAMAGES, LOST PROFITS OR LOSS OF AUDIENCE. NOTHING IN THIS AGREEMENT LIMITS LIABILITY THAT CANNOT BE LIMITED BY LAW, INCLUDING FOR FRAUD OR FOR DEATH OR PERSONAL INJURY CAUSED BY NEGLIGENCE."
        },
        {
          "type": "h3",
          "id": "indemnity",
          "n": "16.3",
          "title": "Indemnity"
        },
        {
          "type": "p",
          "text": "You will defend, indemnify and hold harmless Staryield, its affiliates, officers, employees and agents from claims, losses, fines and reasonable costs, including legal fees, arising from your content, your breach of this Agreement, your breach of law or of a platform’s rules (including disclosure rules), your infringement of anyone’s rights, or your taxes."
        }
      ]
    },
    {
      "id": "governing-law-and-disputes",
      "n": "17",
      "title": "GOVERNING LAW AND DISPUTES",
      "blocks": [
        {
          "type": "p",
          "text": "This Agreement is governed by the laws of the State of Wyoming, excluding its conflict of law rules, as set out in [Section 12.12 of the Terms of Use](/terms#governing-law). Before starting any proceeding, write to us at [partners@staryield.net](mailto:partners@staryield.net) to describe the dispute and try in good faith to settle it for 30 days. Disputes that are not settled are resolved as provided in [Section 12 of the Terms of Use](/terms#informal-dispute-resolution-procedures-and-arbitration) (binding individual arbitration, waiver of class actions and the small claims exception), which applies to this Agreement with the necessary changes, and any court proceeding is subject to the exclusive jurisdiction of the courts located in Wyoming, as stated there. Mandatory protections of the law of your country of residence that cannot be waived are not affected."
        }
      ]
    },
    {
      "id": "general",
      "n": "18",
      "title": "GENERAL",
      "blocks": [
        {
          "type": "ul",
          "items": [
            "Entire agreement. This Agreement, your terms in the portal and the documents it refers to are the whole agreement about the Program and replace earlier discussions. If they conflict, your individually agreed terms prevail over the defaults in this Agreement, and this Agreement prevails over the Terms of Use for matters of the Program.",
            "Assignment. You may not assign or transfer this Agreement or your account. We may assign it to a successor to our business.",
            "Severability and waiver. If a provision is found unenforceable, the rest continues in force. Not enforcing a right is not a waiver of it.",
            "Notices and electronic acceptance. We give notices in the portal and to the email address on your account. Your acceptance in the portal is a valid electronic signature."
          ]
        }
      ]
    },
    {
      "id": "contact",
      "n": "19",
      "title": "CONTACT",
      "blocks": [
        {
          "type": "p",
          "text": "For questions about the Program, write to [partners@staryield.net](mailto:partners@staryield.net). For legal notices, write to Staryield Media LLC, 30 N Gould St, Ste N, Sheridan, WY 82801, United States. For help with your client account, use our [Support center](/contact)."
        }
      ]
    }
  ]
};

export default content;
