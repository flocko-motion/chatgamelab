"""Has OpenAI paint a front portrait of a character in a picture, as LAM needs it.

The key is OPENAI_API_KEY, or the one in ~/.chatgamelab/config.yaml.
"""
import base64
import json
import mimetypes
import os
import re
import sys
import urllib.error
import urllib.request
import uuid
from pathlib import Path

MODEL = "gpt-image-2.6-flare"
PROMPT = (
    "Paint a portrait of {who} in this picture: the same character, the same painted style and "
    "colours. Strictly frontal, looking straight at the viewer, head upright and level, neutral "
    "expression, mouth closed, lips together, eyes open and clearly visible. Head, neck and the "
    "top of the shoulders in frame, the whole head visible with a little space above, face "
    "centred. Even soft light on the face without hard shadows, and a soft shadow under the chin, "
    "so that the jaw stands out from the neck. Plain pure white background, nothing else: no "
    "hands, no objects."
)


def api_key() -> str:
    if os.environ.get("OPENAI_API_KEY"):
        return os.environ["OPENAI_API_KEY"]
    config = Path.home() / ".chatgamelab/config.yaml"
    found = config.exists() and re.search(r"openai:\s*\n\s+apikey:\s*[\"']?([^\s\"']+)", config.read_text())
    if not found:
        sys.exit("no OpenAI key: set OPENAI_API_KEY")
    return found[1]


def main() -> None:
    image, target, who = Path(sys.argv[1]), Path(sys.argv[2]), sys.argv[3]
    kind = mimetypes.guess_type(image.name)[0]
    if kind not in ("image/png", "image/jpeg", "image/webp"):
        sys.exit(f"{image}: only PNG, JPEG and WebP")
    edge = uuid.uuid4().hex
    fields = {"model": MODEL, "prompt": PROMPT.format(who=who), "size": "1024x1024", "quality": "medium",
              "output_format": "jpeg"}
    body = b"".join(
        f'--{edge}\r\nContent-Disposition: form-data; name="{name}"\r\n\r\n{value}\r\n'.encode()
        for name, value in fields.items()
    )
    body += f'--{edge}\r\nContent-Disposition: form-data; name="image"; filename="image"\r\nContent-Type: {kind}\r\n\r\n'.encode()
    body += image.read_bytes() + f"\r\n--{edge}--\r\n".encode()
    request = urllib.request.Request("https://api.openai.com/v1/images/edits", body, {
        "Authorization": f"Bearer {api_key()}",
        "Content-Type": f"multipart/form-data; boundary={edge}",
    })
    try:
        with urllib.request.urlopen(request, timeout=300) as answer:
            painted = json.load(answer)["data"][0]["b64_json"]
    except urllib.error.HTTPError as error:
        try:
            why = json.load(error)["error"]["message"]
        except (ValueError, KeyError, TypeError):
            why = error.reason
        sys.exit(f"OpenAI refused ({error.code}): {why}")
    except urllib.error.URLError as error:
        sys.exit(f"OpenAI could not be reached: {error.reason}")
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_bytes(base64.b64decode(painted))


if __name__ == "__main__":
    main()
