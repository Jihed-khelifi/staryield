"use client";

import * as React from "react";

import { useI18n } from "@/i18n/i18n-provider";
import { creatorsApi, type CreatorLinkRow, type CreatorLinks } from "@/lib/api/creators";
import { useCreatorDashboard, useCreatorPortal, useCreatorUpdates } from "@/lib/creators/portal-provider";
import { useAsync } from "@/lib/use-async";
import { ErrorState } from "@/components/feedback/error-state";
import { TaxBanner } from "@/components/partners/dashboard/tax-banner";
import { RangeTabs, rangePhrase } from "@/components/partners/dashboard/range-tabs";
import { LinkBuilder } from "@/components/partners/links/link-builder";
import { LinkRow } from "@/components/partners/links/link-rows";
import { CardTitle, PageHeading, PortalCard, Shimmer } from "@/components/partners/ui";

/** Put a link at the top of the posts, replacing the one it duplicates (creating is idempotent per platform and post). */
export function withPost(links: CreatorLinks | null, row: CreatorLinkRow): CreatorLinks | null {
  if (!links) return links;
  const rest = links.posts.filter((p) => p.id !== row.id);
  return { ...links, posts: [row, ...rest] };
}

/** `/partners/links` (Figma 1484:12115): the link builder and every link with what it brought in the selected range. */
export function LinksPage() {
  const { text } = useI18n();
  const dashboard = useCreatorDashboard();
  const { range, setRange } = useCreatorPortal();
  const links = useAsync((signal) => creatorsApi.links(range, signal), [range]);
  useCreatorUpdates(["ledger"], links.reload);
  const { data, setData } = links;
  const onCreated = React.useCallback((row: CreatorLinkRow) => setData((current) => withPost(current, row)), [setData]);
  const rows = data ? [data.main, data.code, ...data.posts] : [];

  return (
    <>
      <PageHeading kicker={text("links")} title={text("make a link for every post")} intro={text("one link per post shows you which videos bring people in.")} />
      <TaxBanner dashboard={dashboard} />
      <div className="grid items-start gap-[18px] lg:grid-cols-[minmax(0,2fr)_minmax(260px,1fr)] lg:gap-6">
        <div className="grid min-w-0 gap-6">
          <LinkBuilder mainDisplay={dashboard.link.display} onCreated={onCreated} />
          <section aria-labelledby="links-title" className="grid gap-3" data-testid="links-list">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <CardTitle id="links-title">
                {text("your links")} · {text(rangePhrase(range))}
              </CardTitle>
              <RangeTabs value={range} onChange={setRange} />
            </div>
            {links.error && !data ? (
              <ErrorState error={links.error} onRetry={links.reload} compact title={text("Your links could not be loaded.")} />
            ) : !data ? (
              <div role="status" aria-busy="true" className="grid gap-3">
                <p className="sr-only">{text("Loading your links…")}</p>
                <Shimmer className="h-28" />
                <Shimmer className="h-28" />
              </div>
            ) : (
              <>
                <ul className="m-0 grid list-none gap-3 p-0" aria-busy={links.loading}>
                  {rows.map((row) => (
                    <LinkRow key={`${row.kind}-${row.id ?? row.display}`} row={row} />
                  ))}
                </ul>
                {data.posts.length === 0 ? (
                  <PortalCard as="div" className="text-center text-sm text-theme-text-muted" data-testid="links-empty">
                    {text("No post links yet. Make your first one: it shows up here with its clicks and sign-ups.")}
                  </PortalCard>
                ) : null}
                {links.error ? <ErrorState error={links.error} onRetry={links.reload} compact /> : null}
              </>
            )}
          </section>
        </div>
        <PortalCard className="grid gap-3">
          <CardTitle>{text("Link tips")}</CardTitle>
          <p>{text("Use a different link for each post to compare clicks and sign-ups.")}</p>
          <p>{text("Preview your link and check its destination before sharing it.")}</p>
        </PortalCard>
      </div>
    </>
  );
}
