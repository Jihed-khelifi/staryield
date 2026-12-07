"use client";
/* eslint-disable @next/next/no-img-element -- an object URL of the rendered PNG */

import * as React from "react";
import { AlertCircle, CheckCircle2 } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import { track } from "@/lib/analytics";
import { canShareFile, copyText, downloadBlob, shareFile, shareFileName, shareNative, type ShareMethod } from "@/lib/share/share-actions";
import { sharePageUrl } from "@/lib/share/share-url";
import { renderStoryCard } from "@/lib/share/story-card";
import type { ShareStorySpec } from "@/lib/share/story-spec";
import { useRenderedImage } from "@/lib/share/use-rendered-image";
import { cn } from "@/lib/utils";
import { Skeleton } from "@/components/ui/skeleton";

type Feedback = { tone: "success" | "info" | "error"; message: string; seq: number } | null;

const PILL =
  "rounded-full border border-theme-border px-3.5 py-2 text-[13px] text-theme-text transition-colors hover:bg-theme-accent-soft focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text disabled:opacity-50";

/**
 * "SEO / Share result card" (Figma 1383:2948): the 9:16 story image of a
 * result with "save image", "instagram story" and "copy link". The image is
 * drawn in the browser (`renderStoryCard`) so it carries the viewer's language;
 * "instagram story" opens the share sheet with the PNG when the browser can
 * (Web Share API level 2) and otherwise saves the image and says what to do.
 * Every outcome is announced in a polite live region; a dismissed share sheet
 * is not an error.
 */
export function ShareStoryCard({
  story,
  url,
  className,
  render = renderStoryCard,
}: {
  story: ShareStorySpec;
  /** The link to share. Defaults to the story's page in the viewer's language. */
  url?: string;
  className?: string;
  /** Replaceable renderer (tests). */
  render?: (spec: ShareStorySpec) => Promise<Blob>;
}) {
  const { text, locale } = useI18n();
  const link = React.useMemo(() => url ?? sharePageUrl(story.path, locale), [url, story.path, locale]);
  const { state, retry } = useRenderedImage(story, true, render);
  const [feedback, setFeedbackState] = React.useState<Feedback>(null);
  const [manualLink, setManualLink] = React.useState(false);
  const [sharing, setSharing] = React.useState(false);
  const blob = state.status === "ready" ? state.blob : null;
  const file = React.useMemo(() => (blob ? shareFile(blob, story.kind) : null), [blob, story.kind]);

  // `seq` renews the message's node, so the same outcome twice is announced twice.
  const setFeedback = React.useCallback((next: Omit<NonNullable<Feedback>, "seq">) => setFeedbackState((current) => ({ ...next, seq: (current?.seq ?? 0) + 1 })), []);
  const done = (method: ShareMethod, message: string) => {
    track("share_completed", { kind: story.kind, method });
    setFeedback({ tone: "success", message });
  };

  function save(message: string) {
    if (!blob) return;
    try {
      downloadBlob(blob, shareFileName(story.kind));
      done("download", message);
    } catch {
      setFeedback({ tone: "error", message: text("The image could not be saved. Press and hold the image to save it.") });
    }
  }

  async function shareToStory() {
    if (!file || sharing) return;
    if (!canShareFile(file)) {
      // No share sheet with files in this browser: save the image and say what to do next.
      save(text("Image saved. Open Instagram and add it to your story."));
      return;
    }
    setSharing(true);
    try {
      const outcome = await shareNative({ file, text: story.shareText, url: link, title: story.title });
      if (outcome === "shared") done("native", text("Shared. Thank you!"));
    } catch {
      setFeedback({ tone: "error", message: text("Sharing did not work. You can download the image or copy the link instead.") });
    } finally {
      setSharing(false);
    }
  }

  async function copy() {
    if (await copyText(link)) {
      setManualLink(false);
      done("copy_link", text("Link copied."));
    } else {
      setManualLink(true);
      setFeedback({ tone: "info", message: text("Copy the link below.") });
    }
  }

  const ready = state.status === "ready";
  return (
    <div className={cn("flex flex-col items-center gap-3.5", className)} aria-busy={state.status === "rendering"} data-testid="share-story">
      {state.status === "ready" ? (
        <img
          src={state.url}
          alt={story.alt}
          width={1080}
          height={1920}
          className="aspect-[9/16] max-h-[60dvh] w-[min(300px,70vw)] rounded-[3px] object-contain shadow-[0_4px_30px_1px_rgba(194,154,61,0.14)]"
          data-testid="share-story-preview"
        />
      ) : state.status === "error" ? (
        <div role="alert" className="flex w-full max-w-sm items-start gap-2 rounded-[3px] border border-theme-warning/50 p-3 text-sm text-theme-text" data-testid="share-story-error">
          <AlertCircle aria-hidden className="mt-0.5 size-4 shrink-0 text-theme-warning" />
          <div className="grid gap-2">
            <p>{text("We could not create your image.")}</p>
            <button type="button" className={cn(PILL, "w-fit")} onClick={retry} data-testid="share-story-retry">
              {text("Try again")}
            </button>
          </div>
        </div>
      ) : (
        <div className="grid justify-items-center" data-testid="share-story-loading">
          <p role="status" className="sr-only">
            {text("Preparing your image…")}
          </p>
          <Skeleton className="aspect-[9/16] max-h-[60dvh] w-[min(300px,70vw)] rounded-[3px]" />
        </div>
      )}

      <div className="flex flex-wrap items-start justify-center gap-x-2.5 gap-y-2">
        <button type="button" className={PILL} disabled={!ready} onClick={() => save(text("Image saved. Post it anywhere you like."))} data-testid="share-story-save">
          {text("save image")}
        </button>
        <button type="button" className={PILL} disabled={!ready || sharing} aria-busy={sharing} onClick={() => void shareToStory()} data-testid="share-story-instagram">
          {text("instagram story")}
        </button>
        <button type="button" className={PILL} onClick={() => void copy()} data-testid="share-story-copy">
          {text("copy link")}
        </button>
      </div>

      {manualLink ? (
        <input
          readOnly
          value={link}
          aria-label={text("Link to this page")}
          className="w-full max-w-sm rounded-[3px] border border-theme-border bg-theme-surface px-3 py-2 text-sm text-theme-text"
          onFocus={(event) => event.currentTarget.select()}
          data-testid="share-story-link"
        />
      ) : null}

      <div role="status" aria-live="polite" className="min-h-5 text-center text-sm text-theme-text" data-testid="share-story-feedback">
        {feedback ? (
          <span key={feedback.seq} className={cn(feedback.tone === "error" ? "text-theme-danger-text" : "inline-flex items-center gap-1.5")}>
            {feedback.tone === "success" ? <CheckCircle2 aria-hidden className="size-4 text-theme-success" /> : null}
            {feedback.message}
          </span>
        ) : null}
      </div>
    </div>
  );
}
