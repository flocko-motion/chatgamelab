// Fetches the files by others that the experimental avatar needs (#745) into
// avatar/, which is checked in and which build.mjs copies into the bundle:
// avatarz as its author built it, HeadAudio with its worklet and model, and rig.zip,
// the skeleton and animations every head moves on, taken out of a head. Run it
// only to change the versions; avatar/LICENSES.txt says whose the files are.
import { createHash } from "node:crypto";
import { mkdir, writeFile } from "node:fs/promises";
import { unzipSync, zipSync } from "fflate";

const AVATARZ = "https://raw.githubusercontent.com/payner35/avatarz/54dcccf96f3d73aa58474c51c3417bae484e577c";
// The head the rig is taken from, and the rig's files in it.
const JANE = "https://raw.githubusercontent.com/NavodPeiris/gsplat-talkinghead/5da2574ef3fc9820c3d74cc89e00a0c3c771091a/gsplat-talkinghead/assets/Jane.zip";
const RIG = ["skin.glb", "animation.glb", "vertex_order.json", "iris_occlusion.json"];

// Each file with the start of its SHA-256, so nothing but what was tried is run.
const FILES = [
  ["https://raw.githubusercontent.com/met4citizen/HeadAudio/fda35c9b21197001787ddebdc877e0cd05ffc52e/dist/headaudio.min.mjs", "eeb10865328cafb3b4ccd3481ca6800e"],
  [`${AVATARZ}/dist-browser/avatarz.js`, "4b49c44f0e32dfe6167d62e227f2106b"],
  [`${AVATARZ}/dist-browser/GLTFLoader-CPqKwYJ9.js`, "c87ddf5105e39b4f441d50ba3b70119e"],
  [`${AVATARZ}/dist-browser/gsplat-flame-avatar-renderer.esm.min-BjeZ5NKw.js`, "a854138afbda1185cd74477bc56a95d0"],
  [`${AVATARZ}/dist-browser/rolldown-runtime-DfEuXgQw.js`, "49fff281f26361bfef414eecc7dceab9"],
  [`${AVATARZ}/assets/headaudio/headworklet.min.mjs`, "2c31bb9b85d56f16ced68b64b0282723"],
  [`${AVATARZ}/assets/headaudio/model-en-mixed.bin`, "0358f68989b5861f9b7d18871b010fa6"],
];

process.chdir(import.meta.dirname);
await mkdir("avatar", { recursive: true });
for (const [url, sum] of FILES) await writeFile(`avatar/${url.split("/").at(-1)}`, await download(url, sum));
const jane = unzipSync(await download(JANE, "ceec640517ca4f8acece973af8398d03"));
// The renderer finds the folder by an entry of its own.
const rig = { "rig/": new Uint8Array() };
for (const name of RIG) rig[`rig/${name}`] = jane[`Jane/${name}`];
// A fixed date, so the same files make the same ZIP.
await writeFile("avatar/rig.zip", zipSync(rig, { level: 9, mtime: new Date(2026, 0, 1) }));
console.log("avatar/ is up to date; the next build includes it");

/** A file's bytes, once their SHA-256 is seen to start as given. */
async function download(url, sum) {
  const answer = await fetch(url);
  if (!answer.ok) throw new Error(`${url}: ${answer.status}`);
  const bytes = Buffer.from(await answer.arrayBuffer());
  const got = createHash("sha256").update(bytes).digest("hex");
  if (!got.startsWith(sum)) throw new Error(`${url}: unexpected content, SHA-256 ${got}`);
  return bytes;
}
