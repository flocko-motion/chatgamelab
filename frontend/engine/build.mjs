// Bundles the playback-engine into go/engine/web/dist, where the Go code embeds
// it. Four entry points: the page, the audio worklet (which the browser loads
// by URL and so cannot be bundled into the main script), the preview of a head
// for the web app's editor, and the headless harness that plays a session from
// node. The bundle is gitignored build
// output: frontend/package.json's build:go runs this before Go compiles
// (schemaf's EXTEND.md › build:go).
import { build } from "esbuild";
import { cp, mkdir, readFile, readdir, rm, writeFile } from "node:fs/promises";

// Paths are this folder's, wherever it is run from; esbuild takes its own.
process.chdir(import.meta.dirname);
const absWorkingDir = import.meta.dirname;
// It runs before every dev start and test run, so it says only what is
// wrong; a debugging build lists what it wrote.
const logLevel = process.env.DEV === "1" ? "info" : "warning";

const dist = "../../go/engine/web/dist";

await rm(dist, { recursive: true, force: true });
await mkdir(dist, { recursive: true });

await build({
  absWorkingDir,
  entryPoints: {
    // The playback-engine itself, drivable from node with no browser.
    play: "src/play.ts",
    // The page, and the worklet the browser loads by URL.
    main: "src/ui/main.ts",
    "mic-worklet": "src/ui/mic-worklet.ts",
    // Shows a head in the web app's game editor, which loads it by URL.
    "avatar-preview": "src/ui/avatar-preview.ts",
  },
  outdir: dist,
  bundle: true,
  format: "esm",
  // A dynamic import becomes its own chunk, so a heavy renderer only a few
  // themes use loads when one of them does. The hash keeps apart the chunks
  // that share a name: esbuild calls every shared one "chunk".
  splitting: true,
  chunkNames: "chunks/[name]-[hash]",
  target: "es2022",
  // Sourcemaps only for a debugging build: the release ships none.
  sourcemap: process.env.DEV === "1",
  // The headless entry is read by people debugging a run, so nothing is minified
  // when DEV=1; the page is minified otherwise.
  minify: process.env.DEV !== "1",
  platform: "neutral",
  logLevel,
});

// The loader a host page includes to embed a game: a classic script, not a
// module, so a plain <script src> runs it.
await build({
  absWorkingDir,
  entryPoints: { embed: "src/loader.ts" },
  outdir: dist,
  bundle: true,
  format: "iife",
  target: "es2020",
  minify: process.env.DEV !== "1",
  logLevel,
});

// The stylesheet is bundled so each part of the page can keep its own file and
// @import it; the page still loads one.
await build({
  absWorkingDir,
  entryPoints: { styles: "src/ui/styles.css" },
  outdir: dist,
  bundle: true,
  // Fonts and skin art are copied next to the page under their own names,
  // without a hash, as the chunks, so art files need names unique across
  // skins.
  loader: { ".woff2": "file", ".svg": "file" },
  assetNames: "assets/[name]",
  minify: process.env.DEV !== "1",
  logLevel,
});

await cp("src/ui/index.html", `${dist}/index.html`);

// The experimental avatar (#745), loaded only where it is switched on.
await cp("avatar", `${dist}/avatar`, { recursive: true });

// The playback-engine's texts are the platform's, under playbackEngine in its
// language files. English is bundled; every other language that has them goes
// beside the page as locales/<lang>.json, its playbackEngine part only.
const languageFiles = "../src/i18n/locales";
await mkdir(`${dist}/locales`, { recursive: true });
for (const name of (await readdir(languageFiles)).sort()) {
  const code = name.match(/^([a-z]{2,3})\.json$/)?.[1];
  if (!code || code === "en") continue;
  const texts = JSON.parse(await readFile(`${languageFiles}/${name}`, "utf8")).playbackEngine;
  if (texts) await writeFile(`${dist}/locales/${code}.json`, JSON.stringify(texts));
}
