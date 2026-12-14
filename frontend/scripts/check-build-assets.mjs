import { checkNoBinaries } from "./binary-assets.mjs";

// Check generated output as well as source. A bundler can emit fonts from cache.
for (const directory of process.argv.slice(2)) await checkNoBinaries(directory);
