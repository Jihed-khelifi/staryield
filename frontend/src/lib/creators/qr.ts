/**
 * QR codes for a creator's link, generated in the browser (nothing is sent anywhere). `qrcode-generator` computes the
 * module matrix; this file turns it into an SVG path for the screen and a PNG for the download.
 */
import qrcode from "qrcode-generator";

/** Quiet zone around the code, in modules (the QR specification asks for 4). */
export const QR_QUIET_ZONE = 4;

/** The dark modules of `data`, row by row (error correction M: a printed or screenshotted code still scans). */
export function qrMatrix(data: string): boolean[][] {
  const code = qrcode(0, "M");
  code.addData(data);
  code.make();
  const size = code.getModuleCount();
  return Array.from({ length: size }, (_, row) => Array.from({ length: size }, (_, col) => code.isDark(row, col)));
}

/** One SVG path (unit modules, quiet zone included) drawing every dark module. */
export function qrPath(matrix: boolean[][], quiet = QR_QUIET_ZONE): string {
  const parts: string[] = [];
  matrix.forEach((row, y) => {
    let x = 0;
    while (x < row.length) {
      if (!row[x]) {
        x++;
        continue;
      }
      const start = x;
      while (x < row.length && row[x]) x++;
      parts.push(`M${start + quiet} ${y + quiet}h${x - start}v1h${-(x - start)}z`);
    }
  });
  return parts.join("");
}

export function qrViewBoxSize(matrix: boolean[][], quiet = QR_QUIET_ZONE): number {
  return matrix.length + quiet * 2;
}

/** A PNG of the code (dark on white, `size` px square, whole pixels per module). */
export function qrPng(data: string, size = 1024): Promise<Blob> {
  const matrix = qrMatrix(data);
  const total = qrViewBoxSize(matrix);
  const scale = Math.max(1, Math.floor(size / total));
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = total * scale;
  const context = canvas.getContext("2d");
  if (!context) return Promise.reject(new Error("canvas unavailable"));
  context.fillStyle = "#ffffff";
  context.fillRect(0, 0, canvas.width, canvas.height);
  context.fillStyle = "#211f1a";
  matrix.forEach((row, y) =>
    row.forEach((dark, x) => {
      if (dark) context.fillRect((x + QR_QUIET_ZONE) * scale, (y + QR_QUIET_ZONE) * scale, scale, scale);
    }),
  );
  return new Promise((resolve, reject) => canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error("png failed"))), "image/png"));
}

/** Save a blob as a file (an object URL on a temporary link). */
export function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
