"""One frontal portrait on white -> a head: an offset.ply for the rig all heads share.

LAM-20K makes the Gaussians; the rig brings its animations and so the shape of
the skull.
"""
import argparse
import json
import math
import subprocess
import sys
import time
from pathlib import Path

import numpy as np
from PIL import Image, ImageOps

import bundle

HERE = Path(__file__).resolve().parent
MODEL = HERE / ".cache/model/LAMReconstruct_float.mlpackage"
FACE = HERE / ".cache/face"
RIG = HERE.parents[1] / "frontend/engine/avatar/rig.zip"
SIZE = 518
# Where the eyes belong, as shares of the picture's side: the point between
# them, and how far they are apart. LAM puts the face onto a head of one fixed
# shape, so in a portrait framed otherwise the chin runs into the neck.
EYES_X, EYES_Y, EYES_APART = 0.5, 0.424, 0.160


def find_eyes(path: Path) -> list:
    """Both pupils in pixels; exits unless the portrait shows one face, from the front."""
    faces = json.loads(subprocess.run([str(FACE), str(path)], check=True, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL).stdout)
    if not faces or len(faces[0]["eyes"]) != 2:
        sys.exit(f"{path}: no face found. If it has one, a troll's for instance, say where its pupils are: --eyes x,y,x,y")
    if len(faces) > 1:
        sys.exit(f"{path}: {len(faces)} faces; a portrait shows one")
    if abs(faces[0]["turned"]) > 15 or abs(faces[0]["tilted"]) > 15:
        sys.exit(f"{path}: the head is turned or tilted; it has to face the viewer")
    return faces[0]["eyes"]


def prepare(path: Path, eyes: list) -> Image.Image:
    """The portrait on white, scaled and moved so that its eyes are where they belong."""
    image = Image.open(path).convert("RGBA")
    image = Image.alpha_composite(Image.new("RGBA", image.size, "white"), image).convert("RGB")
    (x1, y1), (x2, y2) = eyes
    side = math.hypot(x2 - x1, y2 - y1) / EYES_APART
    left, top = (x1 + x2) / 2 - EYES_X * side, (y1 + y2) / 2 - EYES_Y * side
    # Beyond the portrait's edges it goes on in white.
    margin = math.ceil(max(0, -left, -top, left + side - image.width, top + side - image.height))
    image = ImageOps.expand(image, margin, "white")
    box = (left + margin, top + margin, left + margin + side, top + margin + side)
    return image.resize((SIZE, SIZE), Image.LANCZOS, box=box)


def reconstruct(image: Image.Image) -> np.ndarray:
    import coremltools as ct

    model = ct.models.MLModel(str(MODEL), compute_units=ct.ComputeUnit.CPU_AND_GPU)
    out = model.predict({"input_image": image})["gaussian_attributes"]
    return np.asarray(out, dtype=np.float32).reshape(bundle.COUNT, 14)


def main() -> None:
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("portrait", type=Path)
    args.add_argument("--name", required=True)
    args.add_argument("--rig", type=Path, default=RIG, help="the rig the head is for")
    args.add_argument("--eyes", help="the pupils as x,y,x,y in pixels, where no face is found")
    args = args.parse_args()
    if args.eyes:
        x1, y1, x2, y2 = map(float, args.eyes.split(","))
        eyes = [[x1, y1], [x2, y2]]
    else:
        eyes = find_eyes(args.portrait)

    start = time.time()
    raw = reconstruct(prepare(args.portrait, eyes))
    skin = bundle.read_bundle(args.rig)["skin.glb"]
    target = HERE / f"out/{args.name}.ply"
    target.parent.mkdir(exist_ok=True)
    target.write_bytes(bundle.write_ply(bundle.from_lam(raw, bundle.rig_vertices(skin))))
    print(f"{target} in {time.time() - start:.0f} s")


if __name__ == "__main__":
    main()
