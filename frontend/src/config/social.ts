/**
 * Staryield's social profiles, shown in every footer (Figma "Footer /
 * Corporate", 1283:2192; icons 1610:13882). The icons are the Figma exports
 * (Simple Icons, 20px, theme text colour) in the R2 registry's
 * `assets/v3/social/` set: r2-images.json is the single source of the URLs.
 *
 * A network without a profile yet (Pinterest, YouTube Shorts) is a
 * `PendingSocialProfile`: it has no `href`, so the type system keeps it out of
 * `SocialLink` and `visibleSocialLinks()` never renders it. Give it an `href`
 * to show it.
 */
import registry from "@/data/r2-images.json";

export type SocialId = "facebook" | "instagram" | "tiktok" | "x" | "threads" | "pinterest" | "youtubeshorts";

type SocialProfileBase = {
  id: SocialId;
  /** Platform name (brand names are not translated). */
  label: string;
};

/** A profile that can be linked. */
export type SocialLink = SocialProfileBase & { href: string; icon: string };
/** A network we are on the design for but have no profile URL for yet. */
export type PendingSocialProfile = SocialProfileBase & { href?: undefined; icon: string };
export type SocialProfile = SocialLink | PendingSocialProfile;

/** Rendered size in px, as designed. */
export const SOCIAL_ICON_SIZE = 20;

const ICON_PREFIX = "assets/v3/social/";
const iconUrls = new Map(registry.map((asset) => [asset.key, asset.url] as const));

function socialIcon(id: SocialId): string {
  const key = [...iconUrls.keys()].find((candidate) => candidate.startsWith(`${ICON_PREFIX}${id}-`));
  const url = key ? iconUrls.get(key) : undefined;
  if (!url) throw new Error(`Social icon "${id}" is not in the R2 registry (run npm run assets:upload).`);
  return url;
}

/** In the order of the design. */
export const SOCIAL_PROFILES: readonly SocialProfile[] = [
  { id: "facebook", label: "Facebook", href: "https://www.facebook.com/profile.php?id=61595272673949", icon: socialIcon("facebook") },
  { id: "instagram", label: "Instagram", href: "https://www.instagram.com/staryield/", icon: socialIcon("instagram") },
  { id: "tiktok", label: "TikTok", href: "https://www.tiktok.com/@staryield.community", icon: socialIcon("tiktok") },
  { id: "x", label: "X", href: "https://x.com/StaryieldCoven", icon: socialIcon("x") },
  { id: "threads", label: "Threads", href: "https://www.threads.com/@staryield_community", icon: socialIcon("threads") },
  // No profiles yet: add the URL to show the icon.
  { id: "pinterest", label: "Pinterest", icon: socialIcon("pinterest") },
  { id: "youtubeshorts", label: "YouTube Shorts", icon: socialIcon("youtubeshorts") },
];

function isHttpsUrl(value: string): boolean {
  try {
    return new URL(value).protocol === "https:";
  } catch {
    return false;
  }
}

/** Profiles that can be linked: only absolute https URLs are rendered. */
export function visibleSocialLinks(profiles: readonly SocialProfile[] = SOCIAL_PROFILES): SocialLink[] {
  return profiles.filter((profile): profile is SocialLink => profile.href !== undefined && isHttpsUrl(profile.href));
}
