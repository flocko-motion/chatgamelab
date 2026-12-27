# make-avatar

Makes a talking head for a live character from one portrait, on a Mac with
Apple Silicon. An experiment (#745), not part of the server: heads are made
offline and then given to a game.

    game image → front portrait → head → check in the viewer → game

## In one go

    ./make-head.sh cover.jpg Troll "the troll on the bridge"

paints the portrait with OpenAI (one paid image; the key is `OPENAI_API_KEY` or
the one in `~/.chatgamelab/config.yaml`) and makes the head from it. With
`--portrait` it takes a finished portrait and sends nothing anywhere.

In Claude Code, `/cglhead` does the same and also works out who in the picture
is meant, and checks the portrait.

The steps one by one:

## 1. Front portrait

The head can only be as good as the portrait:

- strictly frontal, head upright, looking into the camera
- neutral expression, **mouth closed**, eyes open
- the whole head, neck and top of the shoulders, face centred
- plain white background, soft light without hard shadows
- square, at least 518 × 518 pixels

A game's image rarely shows its character like that, so have an image model
paint the portrait, with the game's image as the reference. This prompt worked
with `gpt-image-2.6-flare` (image edit, 1024 × 1024, quality medium); replace
the part in brackets:

> Paint a portrait of [the troll on the bridge] in this picture: the same
> character, the same painted style and colours. Strictly frontal, looking
> straight at the viewer, head upright and level, neutral expression, mouth
> closed, lips together, eyes open and clearly visible. Head, neck and the top
> of the shoulders in frame, the whole head visible with a little space above,
> face centred. Even soft light without hard shadows on the face. Plain pure
> white background, nothing else.

Use invented characters, or people who agreed to it. Save the portrait in
`portraits/`, which git ignores.

## 2. Head

    make head PORTRAIT=portraits/troll.png NAME=Troll

writes `out/Troll.zip` in about 10 seconds. The first run also downloads and
unpacks the model, 1.8 GB in `.cache/`. It needs Xcode, for its Python 3.9.

## 3. Check

    make viewer

opens the newest head in the browser. Look at it from the front, turn it, and
let it speak. **Lips** switches between ways of moving the mouth.

What to expect:

- The shape of the skull is always the same human one, so a troll comes out
  more human than its portrait. Colours and painted styles carry over well.
- Hair and headgear fray when the head is turned far.
- A face that is off or smeared usually means the portrait was not frontal or
  its mouth was open. Make a new portrait rather than another head.

## 4. Into a game

By hand for now: put the ZIP into `frontend/engine/avatar/` and its name into
`HEADS` in `frontend/engine/src/ui/avatar-tuning.ts`. Don't commit heads before
the licences below are settled.

## Files

| | |
|---|---|
| `make-head.sh`, `portrait.py` | picture → portrait → head |
| `make_avatar.py` | portrait → head |
| `bundle.py` | the format of a head, and its checks |
| `unpack_model.py` | corrects the downloaded model so it can run |
| `compare.py` | compares a head with the stock ones, number by number |
| `viewer.html`, `lips.mjs`, `serve.py` | the viewer |

## Licences

- The model, [LAM-20K](https://github.com/aigc3d/LAM) in its
  [Core ML version](https://huggingface.co/spizzerp/LAM-20K-CoreML): its sources
  name different licences for the weights, one of them CC BY-NC 4.0. Treat the
  heads as non-commercial.
- The rig comes from the stock head Jane, see
  `frontend/engine/avatar/LICENSES.txt`.
- [HeadAudio](https://github.com/met4citizen/HeadAudio), for the lips: MIT.
