.PHONY: help head viewer model

# First target, so a bare `make` only prints this.
help:
	@echo "make head PORTRAIT=mira.png NAME=Mira   make out/Mira.ply from a frontal portrait on white"
	@echo "make viewer                             look at the heads in out/ and heads/, and let them speak"
	@echo "make model                              only download and unpack the model (1.8 GB in .cache/, which git ignores)"

# LAM-20K for Core ML, https://huggingface.co/spizzerp/LAM-20K-CoreML
MODEL_URL := https://huggingface.co/spizzerp/LAM-20K-CoreML/resolve/main/LAMReconstruct_int8.mlpackage
MODEL     := .cache/model/LAMReconstruct_int8.mlpackage
NET       := Data/com.apple.CoreML/model.mlmodel
WEIGHTS   := Data/com.apple.CoreML/weights/weight.bin

UNPACKED  := .cache/model/LAMReconstruct_float.mlpackage

# coremltools has no build for the newest Pythons; Xcode's 3.9 works.
PYTHON := /usr/bin/python3
VENV   := .cache/venv/bin/python

head: model .cache/face
	@[ -n "$(PORTRAIT)" ] && [ -n "$(NAME)" ] || { echo "usage: make head PORTRAIT=mira.png NAME=Mira"; exit 1; }
	$(VENV) make_avatar.py "$(PORTRAIT)" --name "$(NAME)" $(if $(EYES),--eyes "$(EYES)")

# Finds the eyes, with macOS's Vision.
.cache/face: face.swift
	@mkdir -p $(@D)
	xcrun swiftc -O $< -o $@

viewer: out/speech.wav .cache/player/talking-head.js
	$(PYTHON) serve.py

# The player's own code, so a head looks and speaks here as it does in a game.
ENGINE := ../../frontend/engine/src
.cache/player/talking-head.js: $(ENGINE)/ui/talking-head.ts $(ENGINE)/ui/lips.ts $(ENGINE)/head-bundle.ts
	@[ -d ../../frontend/node_modules ] || (cd ../../frontend && npm ci)
	../../frontend/node_modules/.bin/esbuild $(ENGINE)/ui/talking-head.ts $(ENGINE)/ui/lips.ts --bundle --format=esm --outdir=$(@D) --log-level=warning

out/speech.wav:
	@mkdir -p out
	say -o $@ --data-format=LEI16@24000 "Good morning! What a lovely day. Would you like to try my honey? Papa and mama bear love it, and so will you."

READY  := .cache/venv/.ready

$(READY): requirements.txt
	$(PYTHON) -m venv .cache/venv
	$(VENV) -m pip install -q --disable-pip-version-check -r requirements.txt
	@touch $@

model: $(READY) $(UNPACKED)

$(UNPACKED): unpack_model.py $(MODEL)/Manifest.json $(MODEL)/$(NET) $(MODEL)/$(WEIGHTS) | $(READY)
	@rm -rf $@
	$(VENV) unpack_model.py $(MODEL) $@
	@touch $@

$(MODEL)/$(NET): SHA256 := e8a8b980e41ff2d4c9125e7b6ad4b7cae5ba8a182f6c249105f97bfcf1901054
$(MODEL)/$(WEIGHTS): SHA256 := 6197eb26def3b4f46cc9b21f78e18d9d77e8bf252a4fcc7adda5891cca448dc6

# A file gets its name only once it is complete and is what was tried, so an
# interrupted download is resumed. The manifest has no published checksum.
$(MODEL)/%:
	@mkdir -p $(@D)
	curl -fL -C - --progress-bar -o $@.part $(MODEL_URL)/$*
	@[ -z "$(SHA256)" ] || echo "$(SHA256)  $@.part" | shasum -a 256 -c - || { rm -f $@.part; exit 1; }
	@mv $@.part $@
