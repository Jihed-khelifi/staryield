"use client";

import * as React from "react";

import { useI18n } from "@/i18n/i18n-provider";
import { creatorsApi, PLATFORMS, type CreatorLinkRow, type Platform } from "@/lib/api/creators";
import { toApiError } from "@/lib/api/errors";
import { applyApiError } from "@/lib/forms/server-errors";
import { useSchemaForm } from "@/lib/forms/use-schema-form";
import { creatorLinkSchema, postSlug, POST_NAME_MAX, type CreatorLinkValues } from "@/lib/schemas/creator-link";
import { Form, FormRootError } from "@/components/ui/form";
import { Button } from "@/components/ui/button";
import { ChoicePill, CopyRow, INPUT_CLASS, Notice, PortalCard, PortalField, scrollFocusedIntoView } from "@/components/partners/ui";
import { QrCode, QrDownloadButton } from "@/components/partners/dashboard/link-code-card";

/** The tracked link a post name would get, from the main link ("staryield.net/r/luna" + slug). */
export function previewLink(mainDisplay: string, name: string): string {
  const slug = postSlug(name);
  return slug ? `${mainDisplay}/${slug}` : mainDisplay;
}

/**
 * "make a link for every post" (Figma 1484:12115): 1. the platform, 2. a name only the creator sees (it becomes
 * `utm_content`), 3. the tracked link. Creating is idempotent per platform and post name (the API returns the
 * existing link), so a double tap or a retry never duplicates a row.
 */
export function LinkBuilder({ mainDisplay, onCreated }: { mainDisplay: string; onCreated: (link: CreatorLinkRow) => void }) {
  const { text } = useI18n();
  const form = useSchemaForm(creatorLinkSchema, { defaultValues: { platform: "", post_name: "" } satisfies CreatorLinkValues });
  const [created, setCreated] = React.useState<CreatorLinkRow | null>(null);
  const platform = form.watch("platform");
  const name = form.watch("post_name");
  const platformError = form.formState.errors.platform?.message;
  const nameField = form.register("post_name");

  async function submit(values: CreatorLinkValues) {
    setCreated(null);
    try {
      const link = await creatorsApi.createLink({ platform: values.platform as Platform, post_name: values.post_name.trim() });
      setCreated(link);
      onCreated(link);
      form.reset({ platform: values.platform, post_name: "" });
    } catch (err) {
      const e = toApiError(err);
      if (e.code === "rate_limited" && e.status === 429) {
        form.setError("root.server", { type: e.code, message: text("You reached today's limit of 50 post links. Try again tomorrow.") });
        return;
      }
      applyApiError(form, err, { text, fieldMap: { post_name: "post_name", platform: "platform" } });
    }
  }

  return (
    <PortalCard className="grid gap-4" aria-labelledby="builder-title" data-testid="link-builder">
      <h2 id="builder-title" className="sr-only">
        {text("Make a link for a post")}
      </h2>
      <Form {...form}>
        <form onSubmit={form.handleSubmit(submit)} onFocusCapture={scrollFocusedIntoView} noValidate className="grid gap-4">
          <fieldset className="grid gap-2">
            <legend className="text-sm font-medium text-theme-text">1. {text("where are you posting?")}</legend>
            <div className="flex flex-wrap gap-2" aria-describedby={platformError ? "platform-error" : undefined}>
              {PLATFORMS.map((p) => (
                <ChoicePill
                  key={p}
                  selected={platform === p}
                  onClick={() => form.setValue("platform", p, { shouldValidate: true, shouldTouch: true, shouldDirty: true })}
                  className="min-h-10 border-theme-border/60 px-4"
                  data-testid={`platform-${p}`}
                >
                  {p}
                </ChoicePill>
              ))}
            </div>
            <p id="platform-error" role={platformError ? "alert" : undefined} className="min-h-0 text-[13px] text-theme-danger-text">
              {platformError}
            </p>
          </fieldset>
          <PortalField label={`2. ${text("name this post")}`} error={form.formState.errors.post_name?.message} hint={text("only you see this. it becomes utm_content.")}>
            {(props) => (
              <input
                {...props}
                {...nameField}
                type="text"
                maxLength={POST_NAME_MAX + 20}
                autoComplete="off"
                enterKeyHint="done"
                placeholder={text("full moon tarot pull · 15 dec")}
                className={INPUT_CLASS}
                data-testid="post-name"
              />
            )}
          </PortalField>
          <div className="grid gap-2 rounded-[6px] bg-theme-surface-2 p-4">
            <p className="text-[13px] text-theme-text">3. {text("your tracked link")}</p>
            <p className="text-base font-medium break-all text-theme-text" data-testid="link-preview">
              {previewLink(mainDisplay, name)}
            </p>
            <FormRootError />
            <Button type="submit" variant="primary" size="m" disabled={form.formState.isSubmitting} data-testid="create-link">
              {form.formState.isSubmitting ? text("Creating…") : text("Create link")}
            </Button>
          </div>
        </form>
      </Form>
      {created ? (
        <Notice tone="success" role="status" title={text("your link is ready")} className="gap-2.5" data-testid="link-created">
          <CopyRow value={created.url} shown={created.display} label={text("Copy link")} testId="copy-new-link" />
          <div className="flex items-center gap-3">
            <QrCode value={created.url} className="size-16 shrink-0 rounded-[4px] border border-theme-border" />
            <QrDownloadButton url={created.url} filename={`staryield-${postSlug(created.label) || "link"}-qr.png`} />
          </div>
        </Notice>
      ) : null}
    </PortalCard>
  );
}
