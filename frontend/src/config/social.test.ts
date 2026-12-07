import { describe, expect, it } from "vitest";

import registry from "@/data/r2-images.json";
import { SOCIAL_PROFILES, footerSocialLinks, visibleSocialLinks, type SocialProfile } from "@/config/social";

describe("social profiles", () => {
  it("lists the seven designed platforms in order, then the profiles outside the footer design", () => {
    expect(SOCIAL_PROFILES.map((profile) => profile.id)).toEqual(["facebook", "instagram", "tiktok", "x", "threads", "pinterest", "youtubeshorts", "reddit"]);
    expect(SOCIAL_PROFILES.filter((profile) => profile.footer).map((profile) => profile.id)).toEqual([
      "facebook", "instagram", "tiktok", "x", "threads", "pinterest", "youtubeshorts",
    ]);
  });

  it("keeps every linked profile for the organization (JSON-LD) but only the designed ones in the footer", () => {
    expect(visibleSocialLinks().map((link) => link.id)).toEqual(["facebook", "instagram", "tiktok", "x", "threads", "reddit"]);
    expect(footerSocialLinks().map((link) => link.id)).toEqual(["facebook", "instagram", "tiktok", "x", "threads"]);
  });

  it("only renders profiles with an https URL, so Pinterest and YouTube Shorts are not dead links", () => {
    const extra: SocialProfile[] = [
      { id: "x", label: "X", href: "javascript:alert(1)", icon: "", footer: true },
      { id: "x", label: "X", href: "http://insecure.example", icon: "", footer: true },
      { id: "x", label: "X", href: "not a url", icon: "", footer: true },
      { id: "x", label: "X", href: "", icon: "", footer: true },
      { id: "pinterest", label: "Pinterest", icon: "", footer: true },
    ];
    expect(visibleSocialLinks(extra)).toEqual([]);
  });

  it("uses icons that are registered R2 assets", () => {
    const urls = new Set(registry.map((asset) => asset.url));
    for (const profile of SOCIAL_PROFILES) {
      expect(urls.has(profile.icon), profile.icon).toBe(true);
      // The footer shows only the Version 3 set.
      if (profile.footer) expect(profile.icon).toContain("/assets/v3/social/");
    }
  });
});
