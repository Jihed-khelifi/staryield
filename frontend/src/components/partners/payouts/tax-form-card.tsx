"use client";

import * as React from "react";
import { ArrowRight, FileCheck2, UploadCloud } from "lucide-react";

import { useI18n } from "@/i18n/i18n-provider";
import { creatorsApi, type CreatorDashboard, type TaxKind, type TaxStatus } from "@/lib/api/creators";
import { errorMessage, toApiError } from "@/lib/api/errors";
import { formatShortDate } from "@/lib/creators/format";
import { taxFileProblem, TAX_FORM_URLS, type TaxFileProblem } from "@/lib/creators/tax-file";
import { useCreatorPortal } from "@/lib/creators/portal-provider";
import { useFileDrop } from "@/lib/use-file-drop";
import { cn } from "@/lib/utils";
import { announce } from "@/components/feedback/live-region";
import { TAX_FORM_NAME } from "@/components/partners/dashboard/tax-banner";
import { Button } from "@/components/ui/button";
import { CardTitle, Notice, Pill, PortalCard, type PillTone } from "@/components/partners/ui";

const STATUS: Record<TaxStatus, { tone: PillTone; label: string }> = {
  missing: { tone: "danger", label: "missing" },
  submitted: { tone: "pending", label: "under review" },
  approved: { tone: "success", label: "approved" },
  rejected: { tone: "danger", label: "rejected" },
  external: { tone: "info", label: "handled by Mercury" },
};

const PROBLEMS: Record<TaxFileProblem, string> = {
  empty: "This file is empty. Choose another one.",
  too_large: "This file is larger than 10 MB. Choose a smaller one.",
  type: "Only PDF, JPG or PNG files can be uploaded.",
};

/**
 * "1. tax form" (Figma 1484:12282, 1483:12128): W-8BEN outside the US, W-9 for US creators. Checks the file in the
 * browser (type, size, empty), uploads it (the API stores it encrypted), shows the review status, a rejection
 * reason and the reminder dates. The answer updates the portal's dashboard, so the banners disappear at once.
 */
export function TaxFormCard({ tax }: { tax: CreatorDashboard["tax"] }) {
  const { text, locale } = useI18n();
  const { patch } = useCreatorPortal();
  const [kind, setKind] = React.useState<TaxKind>(tax.required_kind);
  const [problem, setProblem] = React.useState<string | null>(null);
  const [uploading, setUploading] = React.useState(false);
  const [done, setDone] = React.useState(false);
  const input = React.useRef<HTMLInputElement>(null);
  const status = STATUS[tax.status];
  const form = TAX_FORM_NAME[kind];
  // Nothing to upload when the form is approved or handled elsewhere; a submitted one can still be replaced.
  const canUpload = tax.status !== "external";

  async function upload(files: File[]) {
    const file = files[0];
    if (!file || uploading) return;
    setDone(false);
    const invalid = taxFileProblem(file);
    if (invalid) {
      setProblem(text(PROBLEMS[invalid]));
      return;
    }
    setProblem(null);
    setUploading(true);
    try {
      const answer = await creatorsApi.uploadTaxForm(file, kind);
      patch((current) => ({ ...current, tax: answer.tax }));
      setDone(true);
      announce(text("Your tax form was uploaded. We will review it shortly."));
    } catch (err) {
      setProblem(text(errorMessage(toApiError(err))));
    } finally {
      setUploading(false);
      if (input.current) input.current.value = "";
    }
  }

  const drop = useFileDrop({ onFiles: upload, disabled: uploading || !canUpload });

  return (
    <PortalCard id="tax-form" className="grid content-start gap-3 scroll-mt-24" aria-labelledby="tax-title" data-testid="tax-form-card">
      <div className="flex items-center justify-between gap-3">
        <CardTitle id="tax-title" className="text-2xl">
          1. {text("tax form")}
        </CardTitle>
        <Pill tone={status.tone} data-testid="tax-status">
          {text(status.label)}
        </Pill>
      </div>
      <p className="text-[13px] leading-[1.5] text-theme-text-muted">
        {text("outside the US you need a W-8BEN (about 5 minutes). US creators fill in a W-9 through Mercury.")}
      </p>
      {tax.status === "rejected" && tax.reject_reason ? (
        <Notice tone="warning" role="alert" title={text("Why it was not accepted")} data-testid="tax-reject-reason">
          <p className="text-[13px] text-theme-text-muted">{tax.reject_reason}</p>
        </Notice>
      ) : null}
      {tax.status === "submitted" && tax.submitted_at ? (
        <p className="text-[13px] text-theme-text-muted">{text("sent {value0}: we are reviewing it.", { value0: formatShortDate(tax.submitted_at, locale) })}</p>
      ) : null}
      {tax.status === "approved" ? (
        <p className="flex items-center gap-2 text-[13px] text-theme-success-text">
          <FileCheck2 aria-hidden className="size-4" />
          {text("your {value0} is on file.", { value0: TAX_FORM_NAME[tax.kind || tax.required_kind] })}
        </p>
      ) : null}

      {canUpload ? (
        <>
          <div role="radiogroup" aria-label={text("Which form")} className="grid grid-cols-2 gap-1 rounded-[6px] border border-theme-border bg-theme-surface-2 p-1">
            {(["w8ben", "w9"] as const).map((option) => (
              <button
                key={option}
                type="button"
                role="radio"
                aria-checked={kind === option}
                disabled={uploading}
                onClick={() => setKind(option)}
                className={cn(
                  "min-h-10 rounded-[4px] px-2 text-xs focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-theme-text",
                  kind === option ? "border border-theme-accent bg-theme-surface font-semibold text-theme-text" : "text-theme-text-muted",
                )}
              >
                {option === "w8ben" ? text("W-8BEN · outside the US") : text("W-9 · US creators")}
              </button>
            ))}
          </div>
          <div
            {...drop.handlers}
            className={cn(
              "grid justify-items-center gap-1.5 rounded-[6px] border border-dashed border-theme-accent bg-theme-bg px-4 py-6 text-center",
              drop.dragging && "bg-theme-accent-soft",
            )}
            data-testid="tax-dropzone"
          >
            <UploadCloud aria-hidden className="size-6 text-theme-accent" />
            <p className="text-[15px] font-semibold text-theme-text">{text("upload signed {value0}", { value0: form })}</p>
            <p className="text-xs text-theme-text-faint">{text("pdf, jpg or png · up to 10 mb · stored encrypted")}</p>
            <input
              ref={input}
              type="file"
              accept="application/pdf,image/jpeg,image/png,.pdf,.jpg,.jpeg,.png"
              className="sr-only"
              tabIndex={-1}
              aria-hidden
              data-testid="tax-file-input"
              onChange={(event) => void upload(Array.from(event.target.files ?? []))}
            />
            <Button type="button" variant="outlined" size="s" disabled={uploading} onClick={() => input.current?.click()} data-testid="tax-choose-file">
              {text("Choose file")}
            </Button>
            {uploading ? (
              <div role="progressbar" aria-label={text("Uploading…")} className="mt-1 h-1.5 w-full max-w-60 overflow-hidden rounded-full bg-theme-surface-2" data-testid="tax-progress">
                <div className="h-full w-1/3 animate-[tax-upload_1.1s_ease-in-out_infinite] rounded-full bg-theme-accent motion-reduce:animate-none" />
              </div>
            ) : null}
          </div>
          <p role={problem ? "alert" : undefined} className={cn("text-[13px] text-theme-danger-text", !problem && "sr-only")} data-testid="tax-problem">
            {problem}
          </p>
          {done && !problem ? (
            <p role="status" className="text-[13px] text-theme-success-text" data-testid="tax-done">
              {text("Uploaded. We will review it shortly.")}
            </p>
          ) : null}
        </>
      ) : null}
      {tax.reminder_dates.length > 0 && taxStatusNeedsForm(tax.status) ? (
        <p className="text-xs text-theme-text-faint italic">
          {text("we'll remind you by email on {value0}.", { value0: tax.reminder_dates.map((d) => formatShortDate(d, locale)).join(` ${text("and")} `) })}
        </p>
      ) : null}
      <a
        href={TAX_FORM_URLS[kind]}
        target="_blank"
        rel="noopener noreferrer"
        className="inline-flex min-h-9 items-center gap-1 text-[13px] font-medium text-theme-accent-strong focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-theme-text"
      >
        {text("download a blank {value0}", { value0: form })}
        <ArrowRight aria-hidden className="size-3.5" />
        <span className="sr-only">{text("(opens the IRS website)")}</span>
      </a>
    </PortalCard>
  );
}

function taxStatusNeedsForm(status: TaxStatus): boolean {
  return status === "missing" || status === "rejected";
}
