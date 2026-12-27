"""One frontal portrait on white -> a head bundle for avatarz.

LAM-20K makes the Gaussians; the rig, its animations and so the shape of the
skull are those of an existing bundle.
"""
import argparse
import time
from pathlib import Path

import numpy as np
from PIL import Image

import bundle

HERE = Path(__file__).resolve().parent
MODEL = HERE / ".cache/model/LAMReconstruct_float.mlpackage"
RIG = HERE.parents[1] / "frontend/engine/avatar/Jane.zip"
SIZE = 518


def prepare(path: Path) -> Image.Image:
    """The portrait's middle square on white, as LAM was shown its faces."""
    image = Image.open(path).convert("RGBA")
    image = Image.alpha_composite(Image.new("RGBA", image.size, "white"), image).convert("RGB")
    side = min(image.size)
    left, top = (image.width - side) // 2, (image.height - side) // 2
    return image.crop((left, top, left + side, top + side)).resize((SIZE, SIZE), Image.LANCZOS)


def reconstruct(image: Image.Image) -> np.ndarray:
    import coremltools as ct

    model = ct.models.MLModel(str(MODEL), compute_units=ct.ComputeUnit.CPU_AND_GPU)
    out = model.predict({"input_image": image})["gaussian_attributes"]
    return np.asarray(out, dtype=np.float32).reshape(bundle.COUNT, 14)


def main() -> None:
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("portrait", type=Path)
    args.add_argument("--name", required=True)
    args.add_argument("--rig", type=Path, default=RIG, help="bundle to take the rig from")
    args = args.parse_args()

    start = time.time()
    raw = reconstruct(prepare(args.portrait))
    (HERE / "out").mkdir(exist_ok=True)
    np.save(HERE / f"out/{args.name}.npy", raw)
    files = bundle.read_bundle(args.rig)
    files["offset.ply"] = bundle.write_ply(bundle.from_lam(raw, bundle.rig_vertices(files["skin.glb"])))
    target = HERE / f"out/{args.name}.zip"
    bundle.write_bundle(target, files)
    print(f"{target} in {time.time() - start:.0f} s")


if __name__ == "__main__":
    main()
