/** Client-side checks of a tax form before it is uploaded (the API sniffs the bytes and repeats every check). */
import { TAX_FORM_MAX_BYTES, TAX_FORM_TYPES, type TaxKind } from "@/lib/api/creators";

export type TaxFileProblem = "empty" | "too_large" | "type";

const EXTENSION_TYPES: Record<string, (typeof TAX_FORM_TYPES)[number]> = {
  pdf: "application/pdf",
  jpg: "image/jpeg",
  jpeg: "image/jpeg",
  png: "image/png",
};

/** The first problem with a file, or null when it can be sent. Some browsers give no MIME type: the extension then decides. */
export function taxFileProblem(file: Pick<File, "name" | "size" | "type">): TaxFileProblem | null {
  if (file.size === 0) return "empty";
  if (file.size > TAX_FORM_MAX_BYTES) return "too_large";
  const extension = file.name.split(".").pop()?.toLowerCase() ?? "";
  const type = file.type || EXTENSION_TYPES[extension] || "";
  return (TAX_FORM_TYPES as readonly string[]).includes(type) ? null : "type";
}

/** The official blank forms (IRS). */
export const TAX_FORM_URLS: Record<TaxKind, string> = {
  w9: "https://www.irs.gov/pub/irs-pdf/fw9.pdf",
  w8ben: "https://www.irs.gov/pub/irs-pdf/fw8ben.pdf",
};
