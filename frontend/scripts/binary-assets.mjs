import { readdir } from "node:fs/promises";
import { extname } from "node:path";

const assetTypes = new Set([".png", ".jpg", ".jpeg", ".svg", ".webp", ".gif", ".avif", ".ico", ".m4a", ".mp3", ".wav", ".ogg", ".woff", ".woff2", ".ttf", ".otf", ".eot", ".mp4", ".webm", ".mov", ".aac", ".flac", ".bmp", ".m4v"]);
export async function checkNoBinaries(directory) {
  for (const entry of await readdir(directory, { withFileTypes: true })) {
    const file = `${directory}/${entry.name}`;
    if (entry.isDirectory()) await checkNoBinaries(file);
    else if (assetTypes.has(extname(file).toLowerCase())) throw new Error(`Serve this asset from R2: ${file}`);
  }
}
