/**
 * Wire types mirroring the Go API views (backend/internal/service). The
 * server is authoritative for every field; the client only renders them.
 */

import type { ChatHold } from "@/lib/api/holds"; // revisions 6.0 (§26.1): free-trial hold

export type Role = "client" | "psychic" | "admin";
export type PresenceStatus = "online" | "busy" | "away" | "offline";
export type Availability = "online" | "away" | "offline";

export type Wallet = { balance: number; held: number; free_minutes: number };

export type Profile = {
  nickname: string;
  birth_date: string;
  birth_time: string;
  birth_place_id: string;
  birth_place: string;
  birth_latitude: number | null;
  birth_longitude: number | null;
  birth_timezone: string;
  location: string;
  mood: string;
  theme: string;
  avatar_url: string;
  notify_horoscope: boolean;
  notify_events: boolean;
  notify_chart: boolean;
};

export type PsychicSelf = {
  slug: string;
  name: string;
  image_url: string;
  availability: Availability;
  rate_per_minute: number;
  listed: boolean;
};

/** The 18+ gate status of the signed-in user (revisions 5.0, §24.6). */
export type AgeStatus = "adult" | "birth_date_required" | "restricted";

export type User = {
  id: string;
  email: string;
  role: Role;
  status: string;
  display_name: string;
  locale: string;
  created_at: string;
  profile: Profile;
  wallet?: Wallet;
  psychic?: PsychicSelf;
  /** revisions 5.0: advisors and admins are always "adult". */
  sign_in_method?: string;
  age_status: AgeStatus;
  /** Growth: the address was confirmed through the e-mailed link (or by Google). */
  email_verified?: boolean;
  /**
   * Growth: the open verification link of an unverified address: when it was
   * sent and when another can be requested. Null when verified, or when no
   * link is waiting (never sent, expired, or the address refuses e-mail).
   */
  email_verification?: { sent_at: string; resend_available_at: string } | null;
  /** Creator program: present for invited-and-accepted creators (the header then offers the partner portal). */
  creator?: { status: "invited" | "active" | "paused" | "ended"; founding: boolean };
};

export type SessionResponse = {
  user: User;
  csrf_token: string;
  access_expires_at: string;
  /** Set when this password sign-in also connected a pending Google identity (§23.1). */
  linked?: "google";
};

export type Service = {
  id: string;
  name: string;
  subtitle: string;
  description: string;
  price_credits: number;
  active: boolean;
  /** Admin-curated ("standard") or the advisor's own offering ("custom"). */
  kind?: "standard" | "custom";
  /** Typical delivery time in days. */
  delivery_days?: number;
};

export type Psychic = {
  related?: AdvisorCard[];
  id: string;
  slug: string;
  name: string;
  headline: string;
  about: string[];
  philosophy: string;
  image_url: string;
  zodiac: string;
  skills: string[];
  rating: number;
  reviews_count: number;
  readings_count: number;
  years_experience: number;
  rate_per_minute: number;
  status: PresenceStatus;
  listed: boolean;
  featured?: boolean;
  services: Service[];
};

/** An advisor as shown on directory and home cards (GET /psychics). */
export type AdvisorCard = Pick<
  Psychic,
  | "slug"
  | "name"
  | "headline"
  | "image_url"
  | "zodiac"
  | "skills"
  | "rating"
  | "reviews_count"
  | "readings_count"
  | "years_experience"
  | "rate_per_minute"
  | "status"
> & { featured: boolean };

/** One numbered page of the advisor directory. */
export type DirectoryPage = {
  summary?: { online: number; readings: number; average_rating: number };
  items: AdvisorCard[];
  page: number;
  page_size: number;
  total: number;
  total_pages: number;
};

export type DirectoryQuery = {
  sort?: "price" | "rating";
  page?: number;
  page_size?: number;
  status?: PresenceStatus;
  q?: string;
  skill?: string;
};

/** A home-page advisor card: "chat" when the advisor can talk now. */
export type FeaturedAdvisor = AdvisorCard & { cta: "chat" | "waitlist" };

export type FeaturedList = {
  items: FeaturedAdvisor[];
  generated_at: string;
  summary?: { advisors: number; readings: number; average_rating: number; reviews: number };
  reviews?: Pick<Review, "rating" | "comment" | "created_at">[];
};

/** An advisor the signed-in client is waiting for (told once when online). */
export type WaitlistEntry = {
  slug: string;
  name: string;
  image_url: string;
  status: PresenceStatus;
  joined_at: string;
};

export type Purchase = {
  id: string;
  pack_id: string;
  credits: number;
  price_cents: number;
  currency: string;
  status: "pending" | "succeeded" | "failed" | "refunded";
  provider: string;
  failure_reason?: string;
  created_at: string;
  completed_at?: string;
  wallet?: Wallet;
  // revisions 6.0 (§26.5): the card used and the invoice issued for it.
  card?: { brand: string; last4: string };
  invoice?: { id: string; number: string };
};

export type Participant = {
  id: string;
  role: Role;
  name: string;
  avatar_url?: string;
  slug?: string;
  status?: PresenceStatus;
  /** The advisor's private nickname for this client (advisor viewer only, §23.4). */
  alias?: string;
};

export type SessionStatus =
  | "requested"
  | "accepted"
  | "active"
  | "disconnected"
  | "ended"
  | "settled"
  | "declined"
  | "expired"
  | "cancelled"
  // revisions 6.0 (§26.1): the next minute could not be paid; open and live, never billed.
  | "held";

export type ChatSession = {
  id: string;
  conversation_id: string;
  status: SessionStatus;
  end_reason?: string;
  client: Participant;
  psychic: Participant;
  rate_per_minute: number;
  requested_at: string;
  expires_at?: string;
  accepted_at?: string;
  started_at?: string;
  disconnected_at?: string;
  disconnected_party?: string;
  grace_expires_at?: string;
  ended_at?: string;
  settled_at?: string;
  next_billing_at?: string;
  active_seconds: number;
  billed_minutes: number;
  pause_on_hold?: boolean;
  free_minutes_used: number;
  credits_charged?: number;
  psychic_earnings?: number;
  // --- FE-CHAT (wave 3): member discount (client) and live earnings (advisor) ---
  /** The advisor's list rate; above rate_per_minute when a member discount applies. */
  list_rate_per_minute?: number;
  /** Client viewer: member discount in percent (absent without one). */
  discount_pct?: number;
  /** Advisor viewer: psychic_earnings in money (minor units of `currency`). */
  psychic_earnings_cents?: number;
  currency?: string;
  // --- end FE-CHAT ---
  // --- revisions 3.0: free mode (§15.4) ---
  /** Requested while free mode was on: the platform pays every minute. */
  sponsored?: boolean;
  sponsored_minutes?: number;
  sponsored_credits?: number;
  /** Advisor viewer, creator program: the reading is a booked partner reading paid with partner minutes. */
  partner?: { minutes_left: number; minutes_total: number; booking_id: string };
  reconnects: number;
  server_time: string;
  // --- revisions 6.0 (§26.1): free-trial hold ---
  /** The open hold while `held`, else the reading's latest expired or revealed hold (the reveal UI after a reload). */
  hold?: ChatHold;
  // --- end revisions 6.0 ---
};

export type SessionSummary = {
  session: ChatSession;
  duration_seconds: number;
  messages: number;
  /** Client viewer: the session can still be rated (§9.2). */
  can_review?: boolean;
  /** Client viewer: the review already left for this session. */
  review?: Review;
};

/** Image attachment metadata (§9.1); bytes are fetched with credentials. */
export type ChatAttachment = {
  id: string;
  content_type: string;
  width: number;
  height: number;
  bytes: number;
};

export type ChatMessage = {
  id: string;
  conversation_id: string;
  /** Absent for messages written outside a live chat (§22.3). */
  session_id?: string;
  /** True when the message was written outside a live chat (no session, never billed). */
  off_session?: boolean;
  sender_id?: string;
  kind: "text" | "system" | "image";
  /** Text, or the (possibly empty) caption of an image message. */
  body: string;
  attachments?: ChatAttachment[];
  client_msg_id?: string;
  created_at: string;
  saved?: boolean;
  /** FE-CHAT (wave 3): position in the conversation (1, 2, 3, … without gaps). */
  seq?: number;
  /** The message this one answers (§23.2). */
  reply_to?: ReplyPreview;
  /** Ids of the participants who liked the message; absent when nobody did (§23.3). */
  liked_by?: string[];
  // --- revisions 6.0 (§26.1): free-trial hold ---
  /** Advisor and admin views: hidden from the client right now. */
  held?: boolean;
  /**
   * Client view: hidden by a hold. `body` is "" and attachments, `reply_to` and `liked_by` are left out. Set to
   * `false` by the web app once the message was revealed, so an older locked copy never hides it again.
   */
  locked?: boolean;
  /** On held or locked messages. */
  hold_id?: string;
  /** Client view of a locked message: characters of the hidden text (at most 2000). */
  body_length?: number;
  // --- end revisions 6.0 ---
};

/** The quoted message shown above a reply (§23.2). */
export type ReplyPreview = {
  id: string;
  seq: number;
  sender_id?: string;
  kind: "text" | "image";
  /** First 140 characters of the body or caption; "" for an image without a caption (and while the quoted message is locked). */
  excerpt: string;
  /** revisions 6.0 (§26.1): the quoted message is hidden from the viewer by a hold. */
  locked?: boolean;
};

/** Answer of PUT/DELETE /chat/messages/:id/like (§23.3). */
export type MessageLikes = { message_id: string; conversation_id: string; seq: number; liked_by: string[] };

/** Realtime `message.liked` (§23.3): `liked_by` is authoritative. */
export type MessageLikedEvent = MessageLikes & { user_id: string; liked: boolean };

/** An advisor's private nickname for a client (§23.4). */
export type ClientAlias = { client_id: string; alias: string; updated_at: string };

/** Realtime `client_alias.updated` (§23.4), sent to the advisor only; `alias: null` when cleared. */
export type ClientAliasEvent = { client_id: string; alias: string | null; updated_at: string };

/** What the caller may still send outside a live chat in one conversation (§22.3). */
export type OffSessionAllowance = {
  /** An active/paused live chat exists: messages go into it, no cap. */
  live: boolean;
  /** Feature on and the caller's role limit is above 0. */
  enabled: boolean;
  /** The conversation has had at least one started live chat. */
  eligible: boolean;
  /** Free mode: no cap. */
  unlimited: boolean;
  limit: number;
  used: number;
  remaining: number;
  resets_at?: string;
};

export type Conversation = {
  id: string;
  counterpart: Participant;
  last_message?: ChatMessage;
  last_message_at?: string;
  unread: number;
  open_session?: ChatSession;
  created_at: string;
  // --- FE-CHAT (wave 3): seq read positions ---
  last_activity_at?: string;
  last_seq?: number;
  /** How far the viewer has read. */
  read_seq?: number;
  /** How far the other participant has read ("Seen"). */
  peer_read_seq?: number;
  // --- end FE-CHAT ---
};

export type PsychicThread = {
  psychic: Psychic;
  conversation?: Conversation;
  open_session?: ChatSession;
  client_open_session?: ChatSession;
};

export type Page<T> = { items: T[]; next_cursor?: string };

// --- FE-CHAT (wave 3): chat paging contracts (backend chat_views.go) ---
/** One inbox page, newest activity first. */
export type InboxPage = { items: Conversation[]; next_cursor?: string; has_more: boolean };
/** One page of history in chronological order; older pages via before_seq=next_before_seq. */
export type MessagePage = { items: ChatMessage[]; has_more: boolean; next_before_seq?: number; next_cursor?: string };
/** Messages after a seq, oldest first (gap filling); last_seq is the conversation head. */
export type SincePage = { items: ChatMessage[]; has_more: boolean; last_seq: number };
/** The caller's read state after moving the read position. */
export type ReadResult = { conversation_id: string; read_seq: number; unread: number };
/** `session.billed`: per started minute, to each participant. */
export type SessionBilledEvent = {
  session_id: string;
  minute: number;
  free: boolean;
  /** Free mode (§15.4): nothing was taken from the wallet. */
  sponsored?: boolean;
  /** Client: credits paid; advisor: the list rate (0 for free minutes). */
  charged: number;
  next_billing_at: string;
  active_seconds: number;
  /** Client only. */
  minutes_remaining?: number;
  wallet?: Wallet;
  /** Advisor only: live earnings so far. */
  psychic_earnings?: number;
  psychic_earnings_cents?: number;
  currency?: string;
};
/** `message.read`: the other participant read up to read_seq. */
export type MessageReadEvent = { conversation_id: string; reader_id: string; read_seq?: number; message_id?: string; read_at?: string };
// --- end FE-CHAT ---

export type LedgerEntry = {
  id: string;
  type: string;
  amount: number;
  held_amount: number;
  balance_after: number;
  held_after: number;
  reference_type?: string;
  reference_id?: string;
  description: string;
  created_at: string;
};

export type CustomRequestStatus =
  | "pending"
  | "accepted"
  | "delivered"
  | "declined"
  | "cancelled"
  | "expired"
  | "disputed"
  | "refunded";

export type CustomRequest = {
  id: string;
  client: Participant;
  psychic: Participant;
  service_id: string;
  service_name: string;
  price_credits: number;
  status: CustomRequestStatus;
  client_note: string;
  preferred_at?: string;
  delivery?: string;
  decline_reason?: string;
  dispute_reason?: string;
  resolution_note?: string;
  accept_by: string;
  deliver_by?: string;
  accepted_at?: string;
  delivered_at?: string;
  closed_at?: string;
  created_at: string;
  wallet?: Wallet;
};

export type EarningsReport = {
  summary: {
    gross_credits: number;
    commission_credits: number;
    net_credits: number;
    sessions: number;
    custom_requests: number;
  };
  entries: Page<{
    id: string;
    source_type: string;
    source_id: string;
    kind: string;
    gross_credits: number;
    net_credits: number;
    created_at: string;
  }>;
};

export type ChartPosition = {
  body: string;
  longitude: number;
  sign: string;
  degree: number;
  minute: number;
  second: number;
  formatted: string;
  house?: number;
  house_label?: string;
  retrograde: boolean;
};

export type Chart = {
  instant: string;
  has_location: boolean;
  house_system?: string;
  sun_sign: string;
  moon_sign: string;
  rising_sign?: string;
  positions: ChartPosition[];
  elements: Record<string, number>;
  birth_date: string;
  birth_time?: string;
  time_known: boolean;
  life_path: number;
  disclaimer: string;
};

export type Horoscope = {
  sign: string;
  date: string;
  text: string;
  focus: string;
  affirmation: string;
  mood: string;
  lucky_number: number;
  compatibility: number;
  compatibility_label: string;
  moon_sign: string;
  moon_phase: string;
};

export type CosmicEvents = {
  lunar: { kind: string; at: string; sign: string }[];
  retrogrades: { body: string; start: string; end: string }[];
};

export type Place = {
  id: string;
  name: string;
  country_code: string;
  country: string;
  latitude: number;
  longitude: number;
  time_zone: string;
};

// --- Platform extensions (docs/platform-extensions.md) ----------------------

/** First-touch campaign attribution sent on sign-up (§5.4). */
export type AttributionInput = {
  click_id?: string;
  utm_source?: string;
  utm_medium?: string;
  utm_campaign?: string;
  utm_content?: string;
  utm_term?: string;
  referrer?: string;
  landing_path?: string;
  first_seen_at?: string;
  /** Analytics visitor id (localStorage `staryield.aid`), only when analytics is allowed (§17). */
  anonymous_id?: string;
  /** growth: referrals — the invite code kept from a `?ref=` link (src/lib/referral.ts). */
  referral_code?: string;
  /** Creator program: a creator code typed at sign-up or kept from a `?code=` link (src/lib/creators/creator-code.ts). */
  creator_code?: string;
};

export type NotificationKind =
  | "chat.requested"
  | "chat.missed"
  | "chat.review_prompt"
  | "review.received"
  | "request.created"
  | "request.updated"
  | "purchase.succeeded"
  | "credits.adjusted"
  | "withdrawal.updated"
  | "photo.approved"
  | "photo.rejected"
  | "support.replied"
  | "broadcast"
  | "waitlist.available"
  | "export.ready"
  | "account.email_change_requested"
  | "account.email_changed"
  | "account.reactivated"
  | "account.google_linked"
  | "account.google_unlinked"
  | "subscription.renewed"
  | "subscription.payment_failed"
  | "subscription.canceled"
  // revisions 5.0 (§24.4): refund requests.
  | "refund_request.received"
  | "refund_request.resolved"
  // revisions 5.1 (§25.5): refunds issued by support or the provider, and the membership confirmation.
  | "payment.refunded"
  | "subscription.started"
  // --- growth: e-mail verification ---
  | "account.email_verified"
  // --- end growth: e-mail verification ---

  // --- growth: referrals ---
  | "referral.joined"
  | "referral.qualified"
  | "referral.reward_granted"
  // --- end growth: referrals ---

  // --- growth: lifecycle and onboarding ---
  | "lifecycle.verify_reminder"
  | "lifecycle.first_reading"
  | "lifecycle.invite_friends"
  | "lifecycle.win_back"
  // --- end growth: lifecycle and onboarding ---

  // --- follow-ups: auto-away ---
  | "availability.auto_away"
  // --- end follow-ups: auto-away ---
  ;

/** Realtime `notification.read` (§23.6): read state changed in another tab or device. */
export type NotificationReadEvent = { ids?: string[]; all?: true; unread: number };

// --- Google sign-in (§23.1) ---
export type GoogleIntent = "signin" | "signup" | "link";

export type GoogleStartInput = {
  intent: GoogleIntent;
  accept_terms?: boolean;
  /** Locale-less same-site path to return to. */
  next?: string;
  locale?: string;
  attribution?: AttributionInput;
};

/** `?result=` values the API sends back to /{locale}/auth/google. */
export type GoogleResult =
  | "signed_in"
  | "signed_up"
  | "linked"
  | "signup_consent"
  | "link_password"
  | "reactivation"
  | "account_disabled"
  | "google_cancelled"
  | "google_state_invalid"
  | "google_email_unverified"
  | "google_account_in_use"
  | "google_not_allowed"
  | "google_unavailable";

/** GET /auth/google/pending: what this browser's sign-in attempt is waiting for. */
export type GooglePending =
  | { kind: "signup_consent"; email: string }
  | { kind: "link_password"; email: string }
  | {
      kind: "reactivation";
      code: "account_deactivated" | "account_closure_pending";
      reactivation_token: string;
      deletion_scheduled_at?: string;
    };

/** GET /me/sign-in-methods. */
export type SignInMethods = {
  password: boolean;
  google?: { email: string; linked_at: string };
  /** Google sign-in is configured on the API. */
  google_available: boolean;
};
// --- end Google sign-in ---

/** An in-app notification (§7.1). Named to avoid the DOM `Notification`. */
export type AppNotification = {
  id: string;
  kind: NotificationKind | (string & {});
  data: Record<string, unknown>;
  /** Locale-less app path ("/profile"); the client prefixes the locale. */
  link: string;
  read_at?: string;
  created_at: string;
};

/** A client's rating of a session (§9.2). */
export type Review = {
  id: string;
  session_id?: string;
  rating: number;
  comment: string;
  status?: "visible" | "hidden";
  author: { name: string; avatar_url?: string };
  created_at: string;
};

/** An advisor's own note about a client (§9.5). */
export type Note = {
  id: string;
  body: string;
  shared: boolean;
  created_at: string;
  updated_at: string;
};

/** A note another advisor shared about the same client (read-only). */
export type SharedNote = {
  id: string;
  body: string;
  author: { name: string; slug: string; avatar_url?: string };
  created_at: string;
  updated_at: string;
};

/** A KPI share; `pct` is null when nobody qualified yet (§8.1). */
export type StatsRatio = { pct: number | null; numerator: number; denominator: number };

export type StatsKPIs = {
  free_to_paid: StatsRatio;
  paid_to_retained: StatsRatio;
  paid_minutes: number;
  retained_repeat_days: { median_days: number | null; sample: number };
  active_hours: { hours: number; in_session_hours: number; tracked_since?: string };
};

/** "Advisor stats overview" cards for a window and the window before it. */
export type StatsOverview = {
  range: { from: string; to: string; tz: string };
  kpis: StatsKPIs;
  previous: StatsKPIs;
};

/** Withdrawable earnings for the advisor's header wallet pill. */
export type PsychicBalance = {
  available_credits: number;
  available_cents: number;
  currency: string;
  reserved_credits: number;
  lifetime_net_credits: number;
};

/** What an advisor sees about the client of a conversation (§9.3). */
export type ClientProfile = {
  id: string;
  name: string;
  /** The advisor's private nickname for this client (§23.4). */
  alias?: string;
  avatar_url?: string;
  online: boolean;
  locale: string;
  country_code?: string;
  age?: number;
  /** YYYY-MM-DD; present whenever the client's birth date is known (§22.6). */
  date_of_birth?: string;
  member_since: string;
  astro?: {
    sun_sign: string;
    sun_sign_uncertain?: boolean;
    moon_sign?: string;
    rising_sign?: string;
    life_path?: number;
    time_known: boolean;
    /** Natal planets; degree and house only when the birth time is known. */
    placements?: { body: string; sign: string; degree?: number; house?: number; retrograde: boolean }[];
  };
  /** Whether the client chose to share their birth city (the date of birth is always shared, §22.6). */
  birth_details_shared: boolean;
  /** Creator program: the client is a partner creator (a badge, and a reminder to treat them like any client). */
  partner_creator?: boolean;
  /** Only present when the city is shared: never the birth time or coordinates. */
  birth_details?: { date_of_birth: string; place?: string };
  horoscope?: { sign: string; date: string; text: string; focus: string; mood: string; affirmation: string };
  history: { sessions: number; minutes: number; first_session_at?: string; last_session_at?: string };
};

export type AnalyticsInterval = "hour" | "day" | "week" | "month";
export type HourLevel = "peak" | "medium" | "low" | "none";
export type ScoreGrade = "excellent" | "good" | "fair" | "needs_attention";

/** Advisor performance dashboard (§8). */
export type PsychicAnalytics = {
  range: { from: string; to: string; tz: string; interval: string };
  earnings: {
    gross_credits: number;
    commission_credits: number;
    net_credits: number;
    sessions: number;
    custom_requests: number;
    series: { bucket: string; net_credits: number; gross_credits: number; sessions: number }[];
  };
  payout: {
    available_credits: number;
    reserved_credits: number;
    paid_credits: number;
    lifetime_net_credits: number;
    cents_per_credit: number;
    currency: string;
    min_withdrawal_credits: number;
  };
  sessions: {
    requested: number;
    accepted: number;
    declined: number;
    expired: number;
    cancelled: number;
    completed: number;
    acceptance_rate: number;
    avg_response_seconds: number;
    avg_duration_seconds: number;
    total_minutes: number;
  };
  clients: {
    unique: number;
    new: number;
    returning: number;
    returning_rate: number;
    top: { name: string; sessions: number; minutes: number }[];
  };
  rating: { average: number; count: number; distribution: Record<"1" | "2" | "3" | "4" | "5", number> };
  score: {
    value: number;
    grade: ScoreGrade;
    components: { acceptance: number; rating: number; retention: number; completion: number; responsiveness: number };
  };
  hours: {
    grid: number[][];
    levels: HourLevel[][];
    best: { weekday: number; hour: number; sessions: number }[];
  };
};

export type WithdrawalMethod = "bank_transfer" | "paypal";
export type WithdrawalStatus = "pending" | "approved" | "paid" | "rejected" | "cancelled";

export type Withdrawal = {
  id: string;
  amount_credits: number;
  amount_cents: number;
  currency: string;
  method: WithdrawalMethod;
  destination_hint: string;
  status: WithdrawalStatus;
  note: string;
  requested_at: string;
  processed_at?: string;
};

// --- Support (contact form) ------------------------------------------------------

/** Contact-form topic; mirrors the API's allow-list. */
export type SupportTopic = "general" | "privacy" | "billing" | "advisor" | "technical";

/** POST /api/v1/support/tickets body. */
export type TicketInput = {
  email: string;
  topic: SupportTopic;
  subject: string;
  message: string;
  consent: boolean;
  name?: string;
};

/** What the sender gets back: a short reference such as SY-7K2M9Q. */
export type TicketReceipt = { reference: string; topic: SupportTopic; created_at: string };

// --- Advisor settings (§8.2) --------------------------------------------------------

/** GET/PATCH /psychic/settings: the advisor's own settings (phone shown to its owner only). */
export type AdvisorSettings = {
  /** Increments on every save; send it back as `expected_version`. */
  version: number;
  /** E.164 ("+14155552671") or "". */
  phone: string;
  /** "+•••••••••71" or "". */
  phone_masked: string;
  headline: string;
  about: string[];
  philosophy: string;
  /** The public profile's skills. */
  modalities: string[];
};

export type AdvisorSettingsPatch = Partial<Pick<AdvisorSettings, "phone" | "headline" | "about" | "philosophy" | "modalities">> & {
  expected_version?: number;
};

export type PhotoSubmissionStatus = "pending" | "approved" | "rejected";

/** A profile photo the advisor submitted; private until an administrator approves it. */
export type PhotoSubmission = {
  id: string;
  status: PhotoSubmissionStatus;
  /** Why it was declined (rejected only). */
  reason?: string;
  width: number;
  height: number;
  bytes: number;
  /** The private image can still be previewed (GET /psychic/photo/image). */
  has_image: boolean;
  submitted_at: string;
  reviewed_at?: string;
};

export type PhotoLimits = { max_bytes: number; max_pixels: number; min_side: number; daily_uploads: number };

/** GET /psychic/photo: the live public photo and the latest submission. */
export type PhotoState = { image_url: string; submission: PhotoSubmission | null; limits: PhotoLimits };

/** The advisor's own custom-request offering ("Customs"). */
export type CustomService = {
  id: string;
  name: string;
  description: string;
  price_credits: number;
  delivery_days: number;
  /** False when the Staryield team has hidden it. */
  active: boolean;
  created_at: string;
  updated_at: string;
};

export type CustomServiceLimits = {
  name_max: number;
  description_max: number;
  min_price_credits: number;
  max_price_credits: number;
  min_delivery_days: number;
  max_delivery_days: number;
};

export type CustomServiceState = { service: CustomService | null; limits: CustomServiceLimits };

export type CustomServiceInput = { name: string; price_credits: number; delivery_days: number; description?: string };

// --- Revisions 3.0 (docs/platform-extensions.md §15–§18) ---------------------------

/** One promo banner of the public site (§15.1), already localized. */
export type SiteBanner = {
  id: string;
  text: string;
  /** "" when the banner has no call to action label. */
  cta_label: string;
  /** href: locale-less path ("/signup") or an allow-listed https URL; "" for "none". */
  action: { type: "link" | "none"; href: string };
  audience: "all" | "anonymous" | "signed_in";
};

/** GET /site/config: public runtime settings (§15.1). */
export type SiteConfig = {
  banners: { rotation_seconds: number; items: SiteBanner[] };
  signup_offer: { enabled: boolean; free_minutes: number };
  free_mode: { active: boolean; ends_at?: string };
  /** Which sign-in providers are configured (§23.1); absent from older APIs. */
  auth?: { google: boolean };
  /** Switched-off features (§25.1): absent from older APIs, which means false. */
  features?: { memberships: boolean };
  /** growth: the invite program (read through `referralProgramOf`); absent from older APIs, which means off. */
  referrals?: { enabled: boolean; reward_minutes: number };
  generated_at: string;
};

/** GET /chat/unread-count and the `chat.unread` realtime event (§18). */
export type ChatUnread = {
  count: number;
  conversations: number;
  conversation_id?: string;
  conversation_unread?: number;
};

export type TicketStatus = "open" | "pending" | "resolved" | "closed";

/** Contact-form request or a report about a chat conversation (§16.4). */
export type TicketKind = "contact" | "chat_report";
export type ChatReportReason = "advisor_unresponsive" | "inappropriate" | "billing" | "technical" | "other";

/** What a conversation report is about (§16.4); interfaces show a localized label instead of the subject. */
export type ChatReportContext = {
  reason: ChatReportReason;
  /** Absent once the conversation is deleted. */
  conversation_id?: string;
  session_id?: string;
  advisor?: { name: string; slug?: string; avatar_url?: string };
  /** started_at, else requested_at, of the linked session. */
  session_started_at?: string;
};

/** POST /api/v1/me/support/chat-reports body (§16.4). */
export type ChatReportInput = {
  conversation_id: string;
  session_id?: string;
  reason: ChatReportReason;
  /** 0–2000 characters; 10–2000 when reason is "other". */
  details?: string;
  /** Newest message seq the reporter saw. */
  seq?: number;
};

/** A requester's support request (§16.2). */
export type CustomerTicketRow = {
  reference: string;
  subject: string;
  topic: SupportTopic;
  status: TicketStatus;
  /** open → support, pending → you, resolved/closed → none. */
  awaiting: "support" | "you" | "none";
  created_at: string;
  last_message_at: string;
  /** revisions 3.1: older API builds omit it (treat as "contact"). */
  kind?: TicketKind;
  report?: ChatReportContext;
};

export type CustomerTicketMessage = {
  id: string;
  author: { type: "customer" | "staff"; name: string };
  body: string;
  created_at: string;
};

export type CustomerTicket = CustomerTicketRow & {
  messages: CustomerTicketMessage[];
  /** False once the request is closed. */
  can_reply: boolean;
};
