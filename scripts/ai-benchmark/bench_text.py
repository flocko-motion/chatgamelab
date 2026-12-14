"""
Text-Teil des KI-Benchmarks: lässt jedes Modell dieselbe Kurzgeschichte schreiben
und schneidet nach genau gleich vielen Ausgabe-Tokens ab (max_output_tokens).
Gemessen werden Zeit bis zum ersten Wort, Gesamtzeit, Tokens pro Sekunde und Kosten.

Hinweis: Bei „denkenden“ Modellen zählen die internen Denk-Tokens zum Limit dazu
und werden wie Ausgabe bezahlt. Deshalb wird der Denkaufwand so niedrig wie
möglich eingestellt und die Denk-Tokens werden getrennt angezeigt.
"""

import json
import re
import socket
import time
import urllib.error
import urllib.request

# Modelle, die standardmäßig angehakt sind (ChatGameLab 1.X nutzt gpt-5.6-luna,
# gpt-5-mini und gpt-5.1; dazu neuere Kandidaten).
DEFAULT_MODELS = ["gpt-5.6-luna", "gpt-5-mini", "gpt-5.1", "gpt-6-luna", "gpt-6.1-terra", "gpt-6.2-sol"]

# Anzeige-Reihenfolge: grob vom ältesten zum neuesten. Unbekannte kommen danach.
MODEL_ORDER = [
    "gpt-4o-mini", "gpt-4o", "gpt-4.1-mini", "gpt-4.1", "o3", "o3-pro",
    "gpt-5-nano", "gpt-5-mini", "gpt-5", "gpt-5-pro", "gpt-5.1", "gpt-5.2", "gpt-5.2-pro",
    "gpt-5.4-nano", "gpt-5.4-mini", "gpt-5.4", "gpt-5.4-pro", "gpt-5.5", "gpt-5.5-pro",
    "gpt-5.6-luna", "gpt-5.6-terra", "gpt-5.6-sol",
    "gpt-6-luna", "gpt-6-sol", "gpt-6-astra", "gpt-6.1-terra", "gpt-6.1-sol", "gpt-6.2-sol", "gpt-6.2-astra",
]

# Offizielle Preise in US-Dollar pro 1 Million Tokens (Standard, Kontext ≤ 272K).
# Quelle: https://developers.openai.com/api/docs/pricing – Stand 25.11.2026.
# Denk-Tokens (reasoning) werden als Ausgabe abgerechnet.
PRICES_PER_MILLION = {
    "gpt-6.2-astra": {"in": 8.00, "out": 40.00},
    "gpt-6.2-sol":   {"in": 2.00, "out": 10.00},
    "gpt-6-astra":   {"in": 10.00, "out": 50.00},
    "gpt-6.1-sol":   {"in": 2.00, "out": 10.00},
    "gpt-6.1-terra": {"in": 1.00, "out": 5.00},
    "gpt-6-luna":    {"in": 0.10, "out": 0.50},
    "gpt-6-sol":     {"in": 2.00, "out": 10.00},
    "gpt-5.6-sol":   {"in": 4.00, "out": 20.00},
    "gpt-5.6-terra": {"in": 2.00, "out": 12.00},
    "gpt-5.6-luna":  {"in": 0.20, "out": 1.20},
    "gpt-5.5":       {"in": 5.00, "out": 30.00},
    "gpt-5.5-pro":   {"in": 30.00, "out": 180.00},
    "gpt-5.4":       {"in": 2.50, "out": 15.00},
    "gpt-5.4-pro":   {"in": 30.00, "out": 180.00},
    "gpt-5.4-mini":  {"in": 0.75, "out": 4.50},
    "gpt-5.4-nano":  {"in": 0.20, "out": 1.25},
    "gpt-5.2":       {"in": 1.75, "out": 14.00},
    "gpt-5.2-pro":   {"in": 21.00, "out": 168.00},
    "gpt-5.1":       {"in": 1.25, "out": 10.00},
    "gpt-5":         {"in": 1.25, "out": 10.00},
    "gpt-5-mini":    {"in": 0.25, "out": 2.00},
    "gpt-5-nano":    {"in": 0.05, "out": 0.40},
    "gpt-5-pro":     {"in": 15.00, "out": 120.00},
    "gpt-4.1":       {"in": 2.00, "out": 8.00},
    "gpt-4.1-mini":  {"in": 0.40, "out": 1.60},
    "gpt-4o":        {"in": 2.50, "out": 10.00},
    "gpt-4o-mini":   {"in": 0.15, "out": 0.60},
    "o3-pro":        {"in": 20.00, "out": 80.00},
    "o3":            {"in": 2.00, "out": 8.00},
}
DEPRECATED = set()  # laut Preisliste vom 25.11.2026 ist kein Textmodell als „Deprecated“ markiert

DEFAULT_MAX_TOKENS = 400       # ≈ 280–300 deutsche Wörter
DEFAULT_MAX_SECONDS = 60
TOKEN_CHOICES = [100, 200, 400, 800, 1600]

DEFAULT_PROMPT = """Schreibe eine spannende Kurzgeschichte auf Deutsch für ein Text-Adventure.

Schauplatz: eine Handelsstadt auf einem Wüstenplaneten mit zwei Sonnen. Hauptfigur: eine junge Kartografin, die auf einer lebendigen Karte einen wachsenden Riss im Himmel entdeckt. Sie muss in der Taverne „Zum durstigen Stern“ einen misstrauischen Piloten überreden, sie zum Ursprung des Risses zu fliegen.

Erzähle lebendig, mit Dialogen, Sinneseindrücken und einer überraschenden Wendung. Die Geschichte soll mindestens 1500 Wörter lang sein. Beginne direkt mit der Geschichte, ohne Überschrift oder Vorbemerkung."""

# Reihenfolge, in der der niedrigste Denkaufwand ausprobiert wird. None = Parameter weglassen
# (für Modelle ohne Denkfunktion). Was bei einem Modell geklappt hat, wird gemerkt.
EFFORT_ATTEMPTS = ["none", "minimal", "low", None]
_effort_cache: dict = {}


def cost_from_usage(model, usage):
    """Berechnete Kosten in USD (None = Preis unbekannt)."""
    if not usage or model not in PRICES_PER_MILLION:
        return None
    p = PRICES_PER_MILLION[model]
    return ((usage.get("input_tokens") or 0) * p["in"] + (usage.get("output_tokens") or 0) * p["out"]) / 1_000_000


def estimate_cost(model, max_tokens, prompt_chars):
    p = PRICES_PER_MILLION.get(model)
    if not p:
        return None
    return ((prompt_chars / 4) * p["in"] + max_tokens * p["out"]) / 1_000_000


def _request(api_key, base_url, path, body=None, timeout=60):
    req = urllib.request.Request(
        base_url.rstrip("/") + path,
        data=None if body is None else json.dumps(body).encode(),
        headers={"Content-Type": "application/json", "Authorization": f"Bearer {api_key}"},
        method="GET" if body is None else "POST",
    )
    return urllib.request.urlopen(req, timeout=timeout)


def _http_error_text(e):
    msg = e.read().decode("utf-8", "replace")
    try:
        msg = json.loads(msg)["error"]["message"]
    except Exception:
        pass
    return f"HTTP {e.code}: {msg[:400]}"


def list_text_models(api_key, base_url):
    """Alle Modelle des Kontos, die nach Textmodell aussehen (ohne Bild-, Audio-, Embedding-Modelle …)."""
    try:
        with _request(api_key, base_url, "/models", timeout=20) as resp:
            data = json.loads(resp.read())
    except urllib.error.HTTPError as e:
        raise RuntimeError(_http_error_text(e))
    skip = ("image", "dall-e", "audio", "realtime", "tts", "whisper", "transcribe", "embedding",
            "moderation", "search", "codex", "computer-use", "sora", "babbage", "davinci")
    ids = sorted(m["id"] for m in data.get("data", []))
    return [i for i in ids if (i.startswith("gpt-") or i.startswith("o") or i.startswith("chat"))
            and not any(s in i for s in skip) and not i[-10:].replace("-", "").isdigit()]


def _stream_once(api_key, base_url, model, prompt, max_tokens, effort, timeout):
    body = {"model": model, "input": prompt, "max_output_tokens": max_tokens, "stream": True, "store": False}
    if effort is not None:
        body["reasoning"] = {"effort": effort}
    result = {"text": "", "ttft_s": None, "final_s": None, "usage": None, "error": None,
              "status": None, "request_id": None, "effort": effort}
    parts = []
    start = time.perf_counter()
    with _request(api_key, base_url, "/responses", body, timeout) as resp:
        result["request_id"] = resp.headers.get("x-request-id")
        for raw in resp:
            line = raw.decode("utf-8", "replace").strip()
            if not line.startswith("data: "):
                continue
            data = line[6:]
            if data == "[DONE]":
                break
            try:
                event = json.loads(data)
            except json.JSONDecodeError:
                continue
            etype = event.get("type", "")
            if etype == "response.output_text.delta":
                if result["ttft_s"] is None:
                    result["ttft_s"] = round(time.perf_counter() - start, 2)
                parts.append(event.get("delta", ""))
            elif etype in ("response.completed", "response.incomplete"):
                r = event.get("response", {})
                result["final_s"] = round(time.perf_counter() - start, 2)
                result["usage"] = r.get("usage")
                result["status"] = r.get("status")
                break
            elif etype in ("error", "response.failed"):
                err = event.get("error") or event.get("response", {}).get("error") or event
                result["error"] = (err.get("message") if isinstance(err, dict) else str(err))[:400]
                break
    result["text"] = "".join(parts)
    return result


def generate(api_key, base_url, model, prompt, max_tokens, timeout=DEFAULT_MAX_SECONDS):
    """Schreibt die Geschichte mit dem niedrigsten möglichen Denkaufwand; bricht nach max_tokens ab."""
    attempts = [_effort_cache[model]] if model in _effort_cache else list(EFFORT_ATTEMPTS)
    last_error = None
    tried = set()
    while attempts:
        effort = attempts.pop(0)
        if effort in tried:
            continue
        tried.add(effort)
        try:
            r = _stream_once(api_key, base_url, model, prompt, max_tokens, effort, timeout)
            _effort_cache[model] = effort
            if r["final_s"] is None and r["error"] is None:
                r["error"] = "Stream endete ohne Abschluss"
            return r
        except urllib.error.HTTPError as e:
            last_error = _http_error_text(e)
            low = last_error.lower()
            if e.code == 400:
                # OpenAI nennt die erlaubten Werte („Supported values are: 'minimal', 'low', …“):
                # dann direkt den niedrigsten davon nehmen.
                allowed = re.findall(r"'([a-z]+)'", last_error.split("Supported values are:", 1)[1]) \
                    if "Supported values are:" in last_error else []
                if allowed:
                    attempts = [allowed[0]] + attempts
                    continue
                # Sonst nur bei Problemen mit dem Denkaufwand die nächste Stufe probieren
                if "reasoning" in low or "effort" in low or "unsupported value" in low:
                    continue
            break
        except (TimeoutError, socket.timeout):
            return {"error": f"zu langsam – nach {timeout} s abgebrochen", "timeout": True, "text": "",
                    "ttft_s": None, "final_s": None, "usage": None, "effort": effort}
        except urllib.error.URLError as e:
            if isinstance(e.reason, (TimeoutError, socket.timeout)):
                return {"error": f"zu langsam – nach {timeout} s abgebrochen", "timeout": True, "text": "",
                        "ttft_s": None, "final_s": None, "usage": None, "effort": effort}
            last_error = f"Netzwerkfehler: {e.reason}"
            break
        except Exception as e:
            last_error = f"{type(e).__name__}: {e}"
            break
    return {"error": last_error, "text": "", "ttft_s": None, "final_s": None, "usage": None, "effort": None}
