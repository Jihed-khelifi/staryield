"use client";
import { useEffect } from "react";

import { captureAttribution } from "@/lib/attribution";
import { captureReferral } from "@/lib/referral";
import { captureCreatorCode } from "@/lib/creators/creator-code";

/** Records campaign landings (UTM / short-link click), invite links (`?ref=`) and creator codes (`?code=`) once per page load. */
export function AttributionCapture() {
  useEffect(() => {
    captureAttribution();
    captureReferral(); // growth: referrals
    captureCreatorCode(); // creator program: `?code=`
  }, []);
  return null;
}
