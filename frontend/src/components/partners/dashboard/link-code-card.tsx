"use client";

import * as React from "react";
import { Download } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import type { CreatorDashboard } from "@/lib/api/creators";
import { downloadBlob, qrMatrix, qrPath, qrPng, qrViewBoxSize } from "@/lib/creators/qr";
import { cn } from "@/lib/utils";
import { useToast } from "@/components/feedback/toast-provider";
import { CopyRow, Kicker, PortalCard } from "@/components/partners/ui";

/** A QR code drawn as one SVG path (decorative: the link is printed next to it). */
export function QrCode({ value, className }: { value: string; className?: string }) {
  const { path, size } = React.useMemo(() => {
    const matrix = qrMatrix(value);
    return { path: qrPath(matrix), size: qrViewBoxSize(matrix) };
  }, [value]);
  return (
    <svg viewBox={`0 0 ${size} ${size}`} role="img" aria-hidden className={className} shapeRendering="crispEdges" data-testid="qr-code">
      <rect width={size} height={size} fill="#ffffff" />
      <path d={path} fill="#211f1a" />
    </svg>
  );
}

/** "Download QR code" for a link: a PNG generated in the browser. */
export function QrDownloadButton({ url, filename, className }: { url: string; filename: string; className?: string }) {
  const { text } = useI18n();
  const toast = useToast();
  const [busy, setBusy] = React.useState(false);
  async function download() {
    setBusy(true);
    try {
      downloadBlob(await qrPng(url), filename);
    } catch {
      toast.show({ tone: "error", message: text("Could not create the QR code. Please try again.") });
    } finally {
      setBusy(false);
    }
  }
  return (
    <button
      type="button"
      onClick={download}
      disabled={busy}
      data-testid="qr-download"
      className={cn(
        "inline-flex min-h-11 items-center justify-center gap-2 rounded-[6px] border border-theme-text px-3.5 py-2.5 font-display text-[11px] tracking-[1px] text-theme-text uppercase hover:bg-theme-accent-soft focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text disabled:opacity-60",
        className,
      )}
    >
      <Download aria-hidden className="size-3.5" />
      {text("Download QR code")}
    </button>
  );
}

/** "My link & code" (Figma 1484:12014): the main link and the code with copy buttons, the audience bonus and the QR. */
export function LinkCodeCard({ link }: { link: CreatorDashboard["link"] }) {
  const { text } = useI18n();
  return (
    <PortalCard className="grid content-start gap-2.5" aria-labelledby="link-code-title" data-testid="link-code-card">
      <Kicker as="h2">
        <span id="link-code-title">{text("My link & code")}</span>
      </Kicker>
      <p className="text-xs font-medium text-theme-text">{text("main link")}</p>
      <CopyRow value={link.url} shown={link.display} label={text("Copy")} testId="copy-link" />
      <p className="text-xs font-medium text-theme-text">{text("code")}</p>
      <CopyRow value={link.code} strong label={text("Copy")} testId="copy-code" />
      <p className="text-[11px] leading-snug text-theme-text-faint italic">
        {text("your code adds {value0} free minutes for your audience, on top of the usual {value1}.", {
          value0: link.code_bonus_minutes,
          value1: link.free_minutes_base,
        })}
      </p>
      <div className="flex flex-wrap items-center gap-3">
        <QrCode value={link.url} className="size-[72px] shrink-0 rounded-[4px] border border-theme-border max-lg:hidden" />
        <QrDownloadButton url={link.url} filename={`staryield-${link.code.toLowerCase()}-qr.png`} className="w-full lg:w-auto" />
      </div>
    </PortalCard>
  );
}
