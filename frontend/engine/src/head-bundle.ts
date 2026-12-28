/**
 * A head is only an offset.ply: how its Gaussians lie on the rig, which all
 * heads share. The renderer loads both in one ZIP, put together here.
 */
import { unzipSync, zipSync } from "fflate";

const FOLDER = "rig/";
const GAUSSIANS = 20018;
const FIELDS = "x y z nx ny nz f_dc_0 f_dc_1 f_dc_2 opacity scale_0 scale_1 scale_2 rot_0 rot_1 rot_2 rot_3".split(" ");
/** All heads are alike in size and header; the platform checks an upload the same way (go/avatar). */
const HEADER = new TextEncoder().encode(
  [
    "ply",
    "format binary_little_endian 1.0",
    `element vertex ${GAUSSIANS}`,
    ...FIELDS.map((name) => `property float ${name}`),
    "end_header\n",
  ].join("\n"),
);
const SIZE = HEADER.length + GAUSSIANS * FIELDS.length * 4;

/** The bytes are no head. The web app's editor knows it by its name. */
export class NotAHead extends Error {
  override readonly name = "NotAHead";
}

/** The ZIP of a head: the rig's files and the head's offset.ply in one folder. Throws NotAHead for bytes that are none. */
export function bundleHead(rig: Uint8Array, head: Uint8Array): Uint8Array<ArrayBuffer> {
  checkHead(head);
  // The renderer finds the folder by an entry of its own.
  const files = { [FOLDER]: new Uint8Array(), ...unzipSync(rig), [`${FOLDER}offset.ply`]: head };
  // Stored, not compressed: it is unpacked again at once.
  return zipSync(files, { level: 0 });
}

/** Throws NotAHead unless the bytes are a head by their size, header and numbers. */
export function checkHead(head: Uint8Array): void {
  if (head.length !== SIZE) throw new NotAHead(`it has ${head.length} bytes, not ${SIZE}`);
  if (HEADER.some((byte, i) => byte !== head[i])) throw new NotAHead("its header is another");
  const numbers = new DataView(head.buffer, head.byteOffset + HEADER.length, head.length - HEADER.length);
  for (let at = 0; at < numbers.byteLength; at += 4) {
    if (!Number.isFinite(numbers.getFloat32(at, true))) throw new NotAHead("a number in it is not finite");
  }
}
