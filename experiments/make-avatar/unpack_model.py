"""Makes the downloaded model usable: plain float weights and the right input.

INT8 weights crash on the GPU, and on the CPU the model needs 14 GB and many
minutes. And its converter put ImageNet's normalisation in front, which LAM
does not have: it was trained on plain RGB from 0 to 1. With it the colours
come out burnt and the face is hardly recognisable.
"""
import sys

import coremltools as ct
import numpy as np
from coremltools.optimize.coreml import decompress_weights

# (x - mean) * factor, made to do nothing.
NEUTRAL = {"pixel_mean_to_fp16": 0, "_inversed_image_y_0_to_fp16": 1}

source, target = sys.argv[1:]
model = decompress_weights(ct.models.MLModel(source, skip_model_load=True))
spec = model.get_spec()
main = spec.mlProgram.functions["main"]
found = set()
for op in main.block_specializations[main.opset].operations:
    name = op.outputs[0].name if op.outputs else None
    if op.type == "const" and name in NEUTRAL:
        value = op.attributes["val"].immediateValue.tensor.bytes
        value.values = np.full(len(value.values) // 2, NEUTRAL[name], "<f2").tobytes()
        found.add(name)
if found != set(NEUTRAL):
    sys.exit(f"the model has no {set(NEUTRAL) - found}; is it another version?")
ct.models.MLModel(spec, weights_dir=model.weights_dir, skip_model_load=True).save(target)
