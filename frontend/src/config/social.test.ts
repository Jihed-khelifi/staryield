import { describe, expect, it } from "vitest";

import registry from "@/data/r2-images.json";
import { SOCIAL_PROFILES, visibleSocialLinks, type SocialProfile } from "@/config/social";

describe("social profiles", () => {
  it("lists the seven designed platforms in order", () => {
    expect(SOCIAL_PROFILES.map((profile) => profile.id)).toEqual(["facebook", "instagram", "tiktok", "x", "threads", "pinterest", "youtubeshorts"]);
  });

  it("only renders profiles with an https URL, so Pinterest and YouTube Shorts are not dead links", () => {
    expect(visibleSocialLinks().map((link) => link.id)).toEqual(["facebook", "instagram", "tiktok", "x", "threads"]);
    const extra: SocialProfile[] = [
      { id: "x", label: "X", href: "javascript:alert(1)", icon: "" },
      { id: "x", label: "X", href: "http://insecure.example", icon: "" },
      { id: "x", label: "X", href: "not a url", icon: "" },
      { id: "x", label: "X", href: "", icon: "" },
      { id: "pinterest", label: "Pinterest", icon: "" },
    ];
    expect(visibleSocialLinks(extra)).toEqual([]);
  });

  it("uses icons that are registered R2 assets", () => {
    const urls = new Set(registry.map((asset) => asset.url));
    for (const profile of SOCIAL_PROFILES) {
      expect(urls.has(profile.icon), profile.icon).toBe(true);
      expect(profile.icon).toContain("/assets/v3/social/");
    }
  });
});
