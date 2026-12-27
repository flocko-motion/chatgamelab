"""Compares a made head with stock ones, Gaussian by Gaussian: whether the
model's output follows the rig's vertex order, and each field its encoding."""
import sys
from pathlib import Path

import numpy as np

import bundle

STOCK = Path(__file__).resolve().parents[2] / "frontend/engine/avatar"


def load(path):
    return bundle.read_ply(bundle.read_bundle(Path(path))["offset.ply"])


made, jane, jack = load(sys.argv[1]), load(STOCK / "Jane.zip"), load(STOCK / "Jack.zip")
mixed = np.random.default_rng(0).permutation(bundle.COUNT)
corr = lambda a, b: np.corrcoef(a, b)[0, 1]
print("correlation:   made-Jane  made-Jack  Jane-Jack  shuffled |  mean made    Jane")
for i, name in enumerate(bundle.FIELDS):
    if name[0] == "n":
        continue
    m, a, b = made[:, i], jane[:, i], jack[:, i]
    print(f"{name:12} {corr(m, a):11.3f} {corr(m, b):10.3f} {corr(a, b):10.3f} {corr(m[mixed], a):9.3f} | {m.mean():9.3f} {a.mean():8.3f}")
apart = np.linalg.norm(made[:, :3] - jane[:, :3], axis=1) * 1000
print("offsets differ from Jane's by, median and 95th percentile: %.1f, %.1f mm" % tuple(np.percentile(apart, [50, 95])))
