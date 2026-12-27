.PHONY: help head viewer model

# First target, so a bare `make` only prints this.
help:
	@echo "make head PORTRAIT=mira.png NAME=Mira   make out/Mira.zip from a frontal portrait on white"
	@echo "make viewer                             look at the heads in out/ and the stock ones, and let them speak"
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

head: model
	@[ -n "$(PORTRAIT)" ] && [ -n "$(NAME)" ] || { echo "usage: make head PORTRAIT=mira.png NAME=Mira"; exit 1; }
	$(VENV) make_avatar.py "$(PORTRAIT)" --name "$(NAME)"

viewer: out/speech.wav .cache/headaudio.min.mjs
	$(PYTHON) serve.py

# HeadAudio (MIT), https://github.com/met4citizen/HeadAudio
.cache/headaudio.min.mjs:
	@mkdir -p $(@D)
	curl -fsSL -o $@.part https://raw.githubusercontent.com/met4citizen/HeadAudio/fda35c9b21197001787ddebdc877e0cd05ffc52e/dist/headaudio.min.mjs
	@echo "eeb10865328cafb3b4ccd3481ca6800ebc86993e41114bbdbc33c327d60c021c  $@.part" | shasum -a 256 -c - || { rm -f $@.part; exit 1; }
	@mv $@.part $@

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
