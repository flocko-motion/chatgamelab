// Fetches the experimental avatar's files (#745) into avatar/, which is checked
// in and which build.mjs copies into the bundle: avatarz as its author built
// it, HeadAudio's worklet and model, and the heads. Run it only to change
// their versions; avatar/LICENSES.txt says whose they are.
import { createHash } from "node:crypto";
import { mkdir, writeFile } from "node:fs/promises";

const AVATARZ = "https://raw.githubusercontent.com/payner35/avatarz/54dcccf96f3d73aa58474c51c3417bae484e577c";
const HEADS = "https://raw.githubusercontent.com/NavodPeiris/gsplat-talkinghead/5da2574ef3fc9820c3d74cc89e00a0c3c771091a";

// Each file with the start of its SHA-256, so nothing but what was tried is run.
const FILES = [
  [`${AVATARZ}/dist-browser/avatarz.js`, "4b49c44f0e32dfe6167d62e227f2106b"],
  [`${AVATARZ}/dist-browser/GLTFLoader-CPqKwYJ9.js`, "c87ddf5105e39b4f441d50ba3b70119e"],
  [`${AVATARZ}/dist-browser/gsplat-flame-avatar-renderer.esm.min-BjeZ5NKw.js`, "a854138afbda1185cd74477bc56a95d0"],
  [`${AVATARZ}/dist-browser/rolldown-runtime-DfEuXgQw.js`, "49fff281f26361bfef414eecc7dceab9"],
  [`${AVATARZ}/assets/headaudio/headworklet.min.mjs`, "2c31bb9b85d56f16ced68b64b0282723"],
  [`${AVATARZ}/assets/headaudio/model-en-mixed.bin`, "0358f68989b5861f9b7d18871b010fa6"],
  [`${HEADS}/gsplat-talkinghead/assets/Jane.zip`, "ceec640517ca4f8acece973af8398d03"],
  [`${HEADS}/gsplat-talkinghead/assets/Jack.zip`, "a958828965812bfc6d3b6ee787779e47"],
  [`${HEADS}/gsplat-talkinghead/assets/John.zip`, "41d384bfe1df47ba3cc6121acab861ef"],
  [`${HEADS}/gsplat-talkinghead/assets/Sasha.zip`, "2b1060bd83d2863cad80562d58b17093"],
];

process.chdir(import.meta.dirname);
await mkdir("avatar", { recursive: true });
for (const [url, sum] of FILES) {
  const answer = await fetch(url);
  if (!answer.ok) throw new Error(`${url}: ${answer.status}`);
  const bytes = Buffer.from(await answer.arrayBuffer());
  const got = createHash("sha256").update(bytes).digest("hex");
  if (!got.startsWith(sum)) throw new Error(`${url}: unexpected content, SHA-256 ${got}`);
  await writeFile(`avatar/${url.split("/").at(-1)}`, bytes);
}
console.log("avatar/ is up to date; the next build includes it");
