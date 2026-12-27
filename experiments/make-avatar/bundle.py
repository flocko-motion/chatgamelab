"""The head bundle avatarz loads: one folder in a ZIP, with the rig and offset.ply.

offset.ply holds one Gaussian per rig vertex, in the rig's vertex order.
"""
import json
import struct
import zipfile
from pathlib import Path

import numpy as np

COUNT = 20018
FIELDS = (
    "x y z nx ny nz f_dc_0 f_dc_1 f_dc_2 opacity "
    "scale_0 scale_1 scale_2 rot_0 rot_1 rot_2 rot_3"
).split()
HEADER = (
    f"ply\nformat binary_little_endian 1.0\nelement vertex {COUNT}\n"
    + "".join(f"property float {name}\n" for name in FIELDS)
    + "end_header\n"
).encode()


def read_ply(data: bytes) -> np.ndarray:
    """The Gaussians as (COUNT, 17), in the order of FIELDS."""
    end = data.index(b"end_header\n") + len(b"end_header\n")
    header = data[:end].decode().split("\n")
    names = [line.split()[-1] for line in header if line.startswith("property")]
    if names != FIELDS or f"element vertex {COUNT}" not in header:
        raise ValueError("offset.ply has other fields or another vertex count than expected")
    return np.frombuffer(data[end:], "<f4").reshape(COUNT, len(FIELDS)).copy()


def write_ply(gaussians: np.ndarray) -> bytes:
    check(gaussians)
    return HEADER + gaussians.astype("<f4").tobytes()


def check(gaussians: np.ndarray) -> None:
    if gaussians.shape != (COUNT, len(FIELDS)):
        raise ValueError(f"expected {(COUNT, len(FIELDS))}, got {gaussians.shape}")
    if not np.isfinite(gaussians).all():
        raise ValueError("NaN or infinite values")
    if np.abs(gaussians[:, :3]).max() > 0.15:
        raise ValueError("positions look absolute; they are offsets from the rig's vertices")
    colours = gaussians[:, 6:9]
    if colours.min() < 0 or colours.max() > 1:
        raise ValueError("colours are plain RGB from 0 to 1")


# From LAM's frame, with the head at the origin, to the rig's, in metres.
LAM_TO_RIG = np.array([-0.0003, 1.6701, 0.0412])


def rig_vertices(skin: bytes) -> np.ndarray:
    """The vertices of skin.glb at rest."""
    size = struct.unpack("<I", skin[12:16])[0]
    scene, blob = json.loads(skin[20:20 + size]), skin[20 + size + 8:]
    accessor = scene["accessors"][scene["meshes"][0]["primitives"][0]["attributes"]["POSITION"]]
    view = scene["bufferViews"][accessor["bufferView"]]
    if accessor["count"] != COUNT:
        raise ValueError(f"the rig has {accessor['count']} vertices, not {COUNT}")
    start = view.get("byteOffset", 0) + accessor.get("byteOffset", 0)
    return np.ndarray((COUNT, 3), "<f4", blob, start, (view.get("byteStride", 12), 4)).copy()


def from_lam(a: np.ndarray, rig: np.ndarray) -> np.ndarray:
    """The Core ML model's output (COUNT, 14) as offset.ply stores it for this rig.

    The model gives positions, not offsets, whatever its README says.
    """
    opacity = np.clip(a[:, 6:7], 0.001, 0.999)
    return np.hstack([
        a[:, 0:3] + LAM_TO_RIG - rig,
        np.zeros((len(a), 3)),
        np.clip(a[:, 3:6], 0, 1),
        np.log(opacity / (1 - opacity)),
        np.log(np.clip(a[:, 7:10], 1e-11, 0.01)),
        a[:, 10:14],  # as LAM has it: reordering it makes spikes
    ]).astype("<f4")


def read_bundle(path: Path) -> dict:
    """The bundle's files by name, without their folder."""
    with zipfile.ZipFile(path) as z:
        return {Path(n).name: z.read(n) for n in z.namelist() if not n.endswith("/")}


def write_bundle(path: Path, files: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with zipfile.ZipFile(path, "w", zipfile.ZIP_DEFLATED) as z:
        z.writestr(f"{path.stem}/", b"")
        for name, data in sorted(files.items()):
            z.writestr(f"{path.stem}/{name}", data)
