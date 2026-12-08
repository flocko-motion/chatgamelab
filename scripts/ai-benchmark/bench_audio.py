"""
Audio-Teil des KI-Benchmarks.

1. Vorlesen (Narration): ein gpt-realtime-Modell schreibt eine kurze Szene und
   spricht sie – über die Realtime-API (WebSocket), genau wie ChatGameLab v2
   (go/engine/internal/adapters/openai/realtime.go). Gemessen: Zeit bis zum
   ersten Ton, Gesamtzeit, Länge der Sprachausgabe, Kosten pro Antwort und pro
   Minute gesprochener Sprache.
2. Spracheingabe (Voice input): eine gesprochene Spielereingabe wird verstanden.
   gpt-audio-* wie in v2 über Chat Completions (hearing.go), dazu reine
   Transkriptionsmodelle zum Vergleich. Gemessen: Dauer, Kosten, Genauigkeit
   (Wortfehlerquote gegenüber dem bekannten Originalsatz).
3. Live voice (gpt-live): wird pro Minute offener Sitzung abgerechnet und
   braucht echte Mikrofon-Gespräche – hier nur als Kostenrechnung.

Nur Python-Standardbibliothek (eigener kleiner WebSocket-Client).
"""

import base64
import difflib
import io
import json
import os
import re
import socket
import ssl
import struct
import subprocess
import tempfile
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid
import wave

# ---------------------------------------------------------------------------
# Modelle und offizielle Preise (USD pro 1 Mio. Tokens bzw. pro Minute)
# Quelle: https://developers.openai.com/api/docs/pricing – Stand 25.11.2026
# ---------------------------------------------------------------------------
NARRATION_MODELS = ["gpt-realtime-2.1-mini", "gpt-realtime-2.1"]
NARRATION_ORDER = ["gpt-realtime-mini", "gpt-realtime", "gpt-realtime-1.5", "gpt-realtime-2",
                   "gpt-realtime-2.1-mini", "gpt-realtime-2.1"]
HEARING_MODELS = ["gpt-audio-mini", "gpt-audio-1.5", "gpt-4o-mini-transcribe", "gpt-transcribe"]
HEARING_ORDER = ["gpt-audio-mini", "gpt-audio", "gpt-audio-1.5",
                 "gpt-4o-mini-transcribe", "gpt-4o-transcribe", "gpt-transcribe"]
# Reine Transkriptionsmodelle laufen über /audio/transcriptions statt Chat Completions.
TRANSCRIBE_MODELS = {"gpt-4o-mini-transcribe", "gpt-4o-transcribe", "gpt-transcribe", "whisper-1"}

PRICES = {
    # Realtime (Vorlesen): Text- und Audio-Tokens getrennt
    "gpt-realtime-2.1":      {"text_in": 4.00, "audio_in": 32.00, "text_out": 24.00, "audio_out": 64.00},
    "gpt-realtime-2.1-mini": {"text_in": 0.60, "audio_in": 10.00, "text_out": 2.40,  "audio_out": 20.00},
    "gpt-realtime-2":        {"text_in": 4.00, "audio_in": 32.00, "text_out": 24.00, "audio_out": 64.00},
    "gpt-realtime-1.5":      {"text_in": 4.00, "audio_in": 32.00, "text_out": 16.00, "audio_out": 64.00},
    "gpt-realtime-mini":     {"text_in": 0.60, "audio_in": 10.00, "text_out": 2.40,  "audio_out": 20.00},
    "gpt-realtime":          {"text_in": 4.00, "audio_in": 32.00, "text_out": 16.00, "audio_out": 64.00},
    # Audio-Modelle (Spracheingabe über Chat Completions)
    "gpt-audio-1.5":         {"text_in": 2.50, "audio_in": 32.00, "text_out": 10.00, "audio_out": 64.00},
    "gpt-audio-mini":        {"text_in": 0.60, "audio_in": 10.00, "text_out": 2.40,  "audio_out": 20.00},
    "gpt-audio":             {"text_in": 2.50, "audio_in": 32.00, "text_out": 10.00, "audio_out": 64.00},
    # Transkription: Token-Preise, sonst Minutenpreis
    "gpt-4o-transcribe":      {"text_in": 2.50, "audio_in": 2.50, "text_out": 10.00, "per_minute": 0.006},
    "gpt-4o-mini-transcribe": {"text_in": 1.25, "audio_in": 1.25, "text_out": 5.00,  "per_minute": 0.003},
    "gpt-transcribe":         {"per_minute": 0.0045},
    "whisper-1":              {"per_minute": 0.006},
}
LIVE_PRICES = {"gpt-live-1": {"active": 0.05, "standby": 0.02}, "gpt-live-1.1": {"active": 0.05, "standby": 0.02}}
DEPRECATED = {"gpt-audio-mini"}  # wird laut OpenAI am 20.01.2027 durch gpt-audio-1.5 ersetzt

VOICES = ["marin", "cedar", "alloy", "ash", "ballad", "coral", "echo", "sage", "shimmer", "verse"]
DEFAULT_VOICE = "marin"
DEFAULT_MAX_SECONDS = 90

NARRATION_INSTRUCTIONS = (
    "Du bist die Erzählstimme eines Text-Adventures. Erzähle auf Deutsch, lebendig und gut verständlich, "
    "in einem ruhigen, spannenden Erzählton. Sprich nur die Erzählung, ohne Vorbemerkung."
)
NARRATION_PROMPT = (
    "Erzähle in genau fünf Sätzen, wie die junge Kartografin Mira die Taverne „Zum durstigen Stern“ betritt: "
    "Hitze, Lärm, Gerüche, ein misstrauischer Pilot am Tresen, und auf ihrer lebendigen Karte wächst ein Riss im Himmel."
)

# Gesprochene Spielereingaben für den Spracheingabe-Test. Die Aufnahmen erzeugt
# die Mac-Sprachausgabe („say“, Stimme Anna), damit der Originaltext genau bekannt ist.
# (Die anderen deutschen Mac-Stimmen sind Roboterstimmen mit falscher Aussprache.)
HEARING_CLIPS = [
    {"id": "befehl", "voice": "Anna",
     "text": "Ich gehe zum Tresen und frage den Piloten, ob er mich heute Nacht zum Riss im Himmel fliegt."},
    {"id": "namen", "voice": "Anna",
     "text": "Ich zeige Mira die Karte von Sel-Kar und lege drei Kristalle auf den Tisch."},
    {"id": "kurz", "voice": "Anna", "text": "Nimm die Fackel und öffne die Tür."},
]
HEARING_SYSTEM = ("Du hörst die gesprochene Eingabe eines Spielers in einem deutschsprachigen Text-Adventure. "
                  "Gib genau wieder, was er sagt, als reinen Text ohne Anführungszeichen oder Kommentar.")


def cost(model, usage, audio_seconds=None):
    """Kosten in USD aus gemeldeten Tokens (oder Minutenpreis). None = unbekannt."""
    p = PRICES.get(model)
    if not p:
        return None
    if usage and any(k in p for k in ("text_in", "audio_in")):
        return (usage.get("text_in", 0) * p.get("text_in", 0) + usage.get("audio_in", 0) * p.get("audio_in", 0)
                + usage.get("text_out", 0) * p.get("text_out", 0)
                + usage.get("audio_out", 0) * p.get("audio_out", 0)) / 1_000_000
    if "per_minute" in p and audio_seconds:
        return p["per_minute"] * audio_seconds / 60
    return None


def wav_bytes(pcm, rate=24000):
    buf = io.BytesIO()
    with wave.open(buf, "wb") as w:
        w.setnchannels(1)
        w.setsampwidth(2)
        w.setframerate(rate)
        w.writeframes(pcm)
    return buf.getvalue()


def wav_seconds(data):
    with wave.open(io.BytesIO(data)) as w:
        return w.getnframes() / w.getframerate()


# ---------------------------------------------------------------------------
# Kleiner WebSocket-Client (RFC 6455), reicht für die Realtime-API
# ---------------------------------------------------------------------------
class WebSocket:
    def __init__(self, url, headers, timeout):
        u = urllib.parse.urlparse(url)
        secure = u.scheme == "wss"
        port = u.port or (443 if secure else 80)
        sock = socket.create_connection((u.hostname, port), timeout=timeout)
        if secure:
            sock = ssl.create_default_context().wrap_socket(sock, server_hostname=u.hostname)
        self.sock = sock
        self.f = sock.makefile("rb")
        key = base64.b64encode(os.urandom(16)).decode()
        path = (u.path or "/") + (("?" + u.query) if u.query else "")
        lines = [f"GET {path} HTTP/1.1", f"Host: {u.hostname}", "Upgrade: websocket", "Connection: Upgrade",
                 f"Sec-WebSocket-Key: {key}", "Sec-WebSocket-Version: 13"]
        lines += [f"{k}: {v}" for k, v in headers.items()]
        sock.sendall(("\r\n".join(lines) + "\r\n\r\n").encode())
        status = self.f.readline().decode("latin-1").strip()
        hdrs = {}
        while True:
            line = self.f.readline().decode("latin-1").strip()
            if not line:
                break
            k, _, v = line.partition(":")
            hdrs[k.strip().lower()] = v.strip()
        if " 101 " not in status + " ":
            body = b""
            if hdrs.get("content-length"):
                body = self.f.read(int(hdrs["content-length"]))
            msg = body.decode("utf-8", "replace")
            try:
                msg = json.loads(msg)["error"]["message"]
            except Exception:
                pass
            raise ConnectionError(f"{status}: {msg[:300]}")

    def send(self, obj):
        data = json.dumps(obj).encode()
        header = bytearray([0x81])
        n = len(data)
        if n < 126:
            header.append(0x80 | n)
        elif n < 65536:
            header += bytes([0x80 | 126]) + struct.pack(">H", n)
        else:
            header += bytes([0x80 | 127]) + struct.pack(">Q", n)
        mask = os.urandom(4)
        header += mask
        self.sock.sendall(bytes(header) + bytes(b ^ mask[i % 4] for i, b in enumerate(data)))

    def _frame(self):
        b1, b2 = self.f.read(2)
        n = b2 & 0x7F
        if n == 126:
            n = struct.unpack(">H", self.f.read(2))[0]
        elif n == 127:
            n = struct.unpack(">Q", self.f.read(8))[0]
        mask = self.f.read(4) if b2 & 0x80 else None
        payload = self.f.read(n)
        if mask:
            payload = bytes(b ^ mask[i % 4] for i, b in enumerate(payload))
        return b1 & 0x80, b1 & 0x0F, payload

    def recv(self):
        """Nächste vollständige Text-Nachricht als dict (Pings werden beantwortet)."""
        parts = []
        while True:
            fin, op, payload = self._frame()
            if op == 0x9:  # Ping → Pong
                header = bytes([0x8A, 0x80 | len(payload)])
                mask = os.urandom(4)
                self.sock.sendall(header + mask + bytes(b ^ mask[i % 4] for i, b in enumerate(payload)))
                continue
            if op == 0x8:
                raise ConnectionError("Verbindung von OpenAI geschlossen")
            if op in (0x1, 0x0):
                parts.append(payload)
                if fin:
                    return json.loads(b"".join(parts))

    def close(self):
        try:
            self.sock.close()
        except Exception:
            pass


# ---------------------------------------------------------------------------
# 1) Vorlesen über die Realtime-API
# ---------------------------------------------------------------------------
def _realtime_usage(u):
    ind, outd = u.get("input_token_details") or {}, u.get("output_token_details") or {}
    return {"text_in": ind.get("text_tokens", 0), "audio_in": ind.get("audio_tokens", 0),
            "text_out": outd.get("text_tokens", 0), "audio_out": outd.get("audio_tokens", 0),
            "total_in": u.get("input_tokens", 0), "total_out": u.get("output_tokens", 0)}


def narrate(api_key, base_url, model, voice, instructions, prompt, timeout=DEFAULT_MAX_SECONDS):
    ws_base = base_url.replace("https://", "wss://").replace("http://", "ws://").rstrip("/")
    res = {"error": None, "ttfa_s": None, "final_s": None, "usage": None, "audio": None,
           "audio_s": None, "transcript": "", "status": None}
    ws = None
    start = time.perf_counter()
    try:
        ws = WebSocket(f"{ws_base}/realtime?model={urllib.parse.quote(model)}",
                       {"Authorization": f"Bearer {api_key}"}, timeout)
        ev = ws.recv()
        if ev.get("type") == "error":
            raise RuntimeError(ev.get("error", {}).get("message", "Fehler beim Öffnen"))
        ws.send({"type": "session.update", "session": {
            "type": "realtime", "instructions": instructions, "output_modalities": ["audio"],
            "audio": {"input": {"turn_detection": None},
                      "output": {"voice": voice, "format": {"type": "audio/pcm", "rate": 24000}}}}})
        ws.send({"type": "conversation.item.create", "item": {
            "type": "message", "role": "user", "content": [{"type": "input_text", "text": prompt}]}})
        start = time.perf_counter()  # ab hier: wie lange der Spieler wartet
        ws.send({"type": "response.create", "response": {"output_modalities": ["audio"]}})
        pcm, text = bytearray(), []
        while True:
            if time.perf_counter() - start > timeout:
                res["error"], res["timeout"] = f"zu langsam – nach {timeout} s abgebrochen", True
                break
            ev = ws.recv()
            t = ev.get("type", "")
            if t in ("response.output_audio.delta", "response.audio.delta"):
                if res["ttfa_s"] is None:
                    res["ttfa_s"] = round(time.perf_counter() - start, 2)
                pcm += base64.b64decode(ev.get("delta", ""))
            elif t in ("response.output_audio_transcript.delta", "response.audio_transcript.delta"):
                text.append(ev.get("delta", ""))
            elif t == "error":
                res["error"] = (ev.get("error") or {}).get("message", "Fehler")[:400]
                break
            elif t == "response.done":
                r = ev.get("response", {})
                res["final_s"] = round(time.perf_counter() - start, 2)
                res["status"] = r.get("status")
                res["usage"] = _realtime_usage(r.get("usage") or {})
                if r.get("status") == "failed":
                    res["error"] = json.dumps((r.get("status_details") or {}).get("error"), ensure_ascii=False)[:400]
                break
        if pcm:
            res["audio"] = wav_bytes(bytes(pcm))
            res["audio_s"] = round(len(pcm) / 48000, 2)  # 24 kHz × 2 Byte
        res["transcript"] = "".join(text)
    except (TimeoutError, socket.timeout):
        res["error"], res["timeout"] = f"zu langsam – nach {timeout} s abgebrochen", True
    except Exception as e:
        res["error"] = f"{type(e).__name__}: {e}"[:400]
    finally:
        if ws:
            ws.close()
    res["cost_usd"] = cost(model, res["usage"])
    return res


# ---------------------------------------------------------------------------
# 2) Spracheingabe
# ---------------------------------------------------------------------------
def make_clip(clip, folder):
    """Erzeugt (einmalig) eine WAV-Aufnahme des Satzes mit der Mac-Sprachausgabe."""
    path = os.path.join(folder, f"clip-{clip['id']}.wav")
    if not os.path.exists(path):
        with tempfile.TemporaryDirectory() as tmp:
            aiff = os.path.join(tmp, "c.aiff")
            subprocess.run(["say", "-v", clip["voice"], "-o", aiff, clip["text"]], check=True, timeout=60)
            subprocess.run(["afconvert", "-f", "WAVE", "-d", "LEI16@24000", "-c", "1", aiff, path],
                           check=True, timeout=60)
    with open(path, "rb") as fh:
        return fh.read(), os.path.basename(path)


def _words(s):
    return re.findall(r"[a-zäöüß0-9-]+", s.lower())


def word_error_rate(reference, heard):
    """Anteil falscher Wörter (0 = perfekt). Ersetzungen, fehlende und zusätzliche Wörter zählen."""
    ref, hyp = _words(reference), _words(heard)
    if not ref:
        return None
    sm = difflib.SequenceMatcher(None, ref, hyp, autojunk=False)
    errors = sum(max(i2 - i1, j2 - j1) for tag, i1, i2, j1, j2 in sm.get_opcodes() if tag != "equal")
    return round(errors / len(ref), 3)


def _post_json(api_key, url, body, timeout):
    req = urllib.request.Request(url, data=json.dumps(body).encode(), method="POST",
                                 headers={"Content-Type": "application/json", "Authorization": f"Bearer {api_key}"})
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        return json.loads(resp.read())


def _post_multipart(api_key, url, fields, file_name, file_data, timeout):
    boundary = uuid.uuid4().hex
    body = bytearray()
    for k, v in fields.items():
        body += f"--{boundary}\r\nContent-Disposition: form-data; name=\"{k}\"\r\n\r\n{v}\r\n".encode()
    body += (f"--{boundary}\r\nContent-Disposition: form-data; name=\"file\"; filename=\"{file_name}\"\r\n"
             f"Content-Type: audio/wav\r\n\r\n").encode() + file_data + f"\r\n--{boundary}--\r\n".encode()
    req = urllib.request.Request(url, data=bytes(body), method="POST", headers={
        "Content-Type": f"multipart/form-data; boundary={boundary}", "Authorization": f"Bearer {api_key}"})
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        return json.loads(resp.read())


def hear(api_key, base_url, model, clip_wav, clip_name, reference, timeout=60):
    res = {"error": None, "final_s": None, "usage": None, "heard": "", "wer": None}
    seconds = wav_seconds(clip_wav)
    res["clip_s"] = round(seconds, 2)
    start = time.perf_counter()
    try:
        if model in TRANSCRIBE_MODELS:
            out = _post_multipart(api_key, base_url.rstrip("/") + "/audio/transcriptions",
                                  {"model": model, "language": "de", "response_format": "json"},
                                  clip_name, clip_wav, timeout)
            res["heard"] = out.get("text", "")
            u = out.get("usage") or {}
            if u.get("type") == "tokens" or "input_tokens" in u:
                d = u.get("input_token_details") or {}
                res["usage"] = {"text_in": d.get("text_tokens", 0),
                                "audio_in": d.get("audio_tokens", u.get("input_tokens", 0)),
                                "text_out": u.get("output_tokens", 0), "audio_out": 0}
        else:
            # Wie v2 (hearing.go): erzwungener Funktionsaufruf als Antwort-Formular
            out = _post_json(api_key, base_url.rstrip("/") + "/chat/completions", {
                "model": model, "modalities": ["text"],
                "messages": [{"role": "system", "content": HEARING_SYSTEM},
                             {"role": "user", "content": [{"type": "input_audio", "input_audio": {
                                 "data": base64.b64encode(clip_wav).decode(), "format": "wav"}}]}],
                "tools": [{"type": "function", "function": {"name": "player_input", "parameters": {
                    "type": "object", "required": ["said"],
                    "properties": {"said": {"type": "string", "description": "Wörtlich, was der Spieler gesagt hat"}}}}}],
                "tool_choice": {"type": "function", "function": {"name": "player_input"}}}, timeout)
            msg = (out.get("choices") or [{}])[0].get("message") or {}
            heard = ""
            for call in msg.get("tool_calls") or []:
                if (call.get("function") or {}).get("name") == "player_input":
                    try:
                        heard = json.loads(call["function"].get("arguments") or "{}").get("said", "")
                    except json.JSONDecodeError:
                        heard = call["function"].get("arguments") or ""
            res["heard"] = heard or msg.get("content") or ""
            u = out.get("usage") or {}
            d = u.get("prompt_tokens_details") or {}
            audio_in = d.get("audio_tokens", 0)
            res["usage"] = {"text_in": max(u.get("prompt_tokens", 0) - audio_in, 0), "audio_in": audio_in,
                            "text_out": u.get("completion_tokens", 0), "audio_out": 0}
        res["final_s"] = round(time.perf_counter() - start, 2)
        res["wer"] = word_error_rate(reference, res["heard"])
    except urllib.error.HTTPError as e:
        msg = e.read().decode("utf-8", "replace")
        try:
            msg = json.loads(msg)["error"]["message"]
        except Exception:
            pass
        res["error"] = f"HTTP {e.code}: {msg[:300]}"
    except (TimeoutError, socket.timeout):
        res["error"], res["timeout"] = f"zu langsam – nach {timeout} s abgebrochen", True
    except Exception as e:
        res["error"] = f"{type(e).__name__}: {e}"[:300]
    res["cost_usd"] = cost(model, res["usage"], seconds)
    return res
