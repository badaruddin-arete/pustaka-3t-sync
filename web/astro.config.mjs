// @ts-check
import { fileURLToPath } from "node:url";
import { defineConfig } from "astro/config";

// Mode demo dibangun untuk GitHub Pages; mode biasa ditanam ke binari Go.
const argumen = process.argv.join(" ");
const demo = process.env.PUBLIC_MODE === "demo" || /--mode[ =]demo\b/.test(argumen);

export default defineConfig({
  output: "static",
  base: demo ? "/pustaka-3t-sync/" : "/",
  trailingSlash: "ignore",
  outDir: demo ? "./dist-demo" : fileURLToPath(new URL("../internal/server/ui", import.meta.url)),
  build: {
    format: "directory",
    // Gaya dan skrip selalu berkas terpisah agar CSP "script-src 'self'" berlaku.
    inlineStylesheets: "never",
    assets: "aset",
  },
  vite: {
    build: { assetsInlineLimit: 0 },
  },
  devToolbar: { enabled: false },
});
