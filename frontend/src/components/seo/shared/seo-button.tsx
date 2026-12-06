import * as React from "react";
import Link from "next/link";

import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";

type Common = { size?: "default" | "lg"; className?: string; children: React.ReactNode };

/**
 * "SEO / Button" (Figma 1383:2850): the amber call to action of the search
 * pages, square-cornered. A link when it has an `href`, else a button. It is
 * the Version 3 primary Button with the SEO page's 3 px corners and padding.
 */
export function SeoButton(props: Common & ({ href: string } & Omit<React.ComponentProps<typeof Link>, "href" | "className" | "children"> | ({ href?: undefined } & Omit<React.ComponentProps<"button">, "className" | "children">))) {
  const { size = "default", className, children, ...rest } = props;
  const classes = cn("rounded-[3px] px-7 text-sm", size === "lg" ? "h-11" : "h-10", className);
  if ("href" in rest && rest.href !== undefined) {
    const { href, ...linkProps } = rest;
    return (
      <Button asChild variant="primary" className={classes}>
        <Link href={href} {...linkProps}>
          {children}
        </Link>
      </Button>
    );
  }
  const { href: _unused, ...buttonProps } = rest;
  void _unused;
  return (
    <Button variant="primary" className={classes} {...buttonProps}>
      {children}
    </Button>
  );
}
