# KI-Benchmark

Kleine lokale Webseite, um OpenAI-Modelle für ChatGameLab nach **Qualität,
Geschwindigkeit und Kosten** zu vergleichen – für **Bilder**, **Texte** und
**Audio**.

Braucht nur Python 3 – keine Zusatzpakete.

## Starten

Doppelklick auf `start.command` (Mac) oder im Terminal:

```bash
python3 scripts/ai-benchmark/server.py
```

Dann öffnet sich http://127.0.0.1:8777. Beenden mit Ctrl+C im Terminal.

Beim ersten Start fragt die Seite nach dem OpenAI-API-Schlüssel. Er wird nur
lokal benutzt und auf Wunsch im Mac-Schlüsselbund gespeichert
(`chatgamelab-ai-benchmark`). Alternativ: Umgebungsvariable `OPENAI_API_KEY`.

## Was die Seite kann

- **Neuer Test:** Modelle × Qualitätsstufen (low/medium/high) mit demselben
  Prompt, Bildgröße, Anzahl Läufe, Zeitlimit (Standard 45 s). Vorher gibt es
  eine Kostenschätzung aus bisherigen Läufen.
- **Zeitlimit:** Was länger braucht, wird abgebrochen. Varianten, die bisher im
  Mittel über dem Limit lagen, werden gar nicht erst versucht; die nächsthöhere
  Stufe wird übersprungen, wenn die Stufe darunter schon über ⅓ des Limits lag.
- **Läufe:** jeder Lauf ist ein eigener Eintrag (← → blättert). Pro Bild:
  Dauer, Tokens, Kosten pro Bild in Cent und pro 1000 Bilder in Dollar.
- **Eindruck:** jedes Bild lässt sich von 0 (unterirdisch) bis 10
  (überragend) bewerten; in der Großansicht mit den Tasten 0–9.
- **Alle Läufe zusammen:** Tabelle mit Median-Zeit, Ø Eindruck, Ø Kosten je
  Modell/Stufe, darunter alle Bilder einer Variante nebeneinander.
- **Weitere Modelle bei OpenAI suchen:** zeigt alle Bildmodelle des Kontos.

Modelle stehen vom ältesten zum neuesten (`MODEL_ORDER` in `bench_image.py`).

## Texte

Alle angehakten Modelle schreiben dieselbe Kurzgeschichte und werden nach
**genau gleich vielen Ausgabe-Tokens** abgeschnitten (`max_output_tokens`,
Standard 400 ≈ 280 Wörter). Gemessen werden:

- **Erstes Wort:** Wartezeit bis der erste Text ankommt (das spürt der Spieler)
- **Gesamtzeit** bis zum Abschneiden
- **Tempo:** sichtbare Tokens pro Sekunde ab dem ersten Wort
- **Kosten** pro Antwort (Cent) und pro 1000 Antworten (Dollar)

Denkende Modelle laufen mit dem niedrigsten erlaubten Denkaufwand (das Tool
liest ihn notfalls aus der Fehlermeldung von OpenAI). Ihre Denk-Tokens zählen
zum Limit, werden als Ausgabe bezahlt und getrennt angezeigt. Jeder Text lässt
sich wie die Bilder von 0 bis 10 bewerten. Preise: `bench_text.py`.

## Audio

Drei Sprachaufgaben, so aufgerufen wie in ChatGameLab v2
(`go/engine/internal/adapters/openai/`):

- **Vorlesen (Narration):** ein gpt-realtime-Modell schreibt eine kurze Szene
  und spricht sie, über die Realtime-API (WebSocket). Gemessen: Zeit bis zum
  ersten Ton, Gesamtzeit, Sprachdauer, Kosten pro Antwort und **pro Minute
  Sprache**. Jede Antwort ist zum Anhören gespeichert und bewertbar.
- **Spracheingabe (Voice input):** drei deutsche Spielereingaben, erzeugt mit
  der Mac-Stimme „Anna“ (Originaltext bekannt). gpt-audio-* wie in v2 über Chat
  Completions mit erzwungenem Funktionsaufruf, dazu Transkriptionsmodelle.
  Gemessen: Zeit, Kosten, Genauigkeit (Anteil richtig verstandener Wörter).
- **Live-Gespräch (gpt-live):** wird pro Minute offener Sitzung abgerechnet und
  braucht ein echtes Mikrofon-Gespräch – deshalb nur als Kostenrechnung.

Preise: `bench_audio.py`. Die Aufnahmen für die Spracheingabe brauchen macOS
(`say`, `afconvert`).

## Kosten

Die Kosten sind **berechnet** (von OpenAI gemeldete Tokens × Preisliste in
`bench_image.py`), keine echte Abrechnung. Die Preise stammen aus der
offiziellen Liste (https://developers.openai.com/api/docs/pricing, Stand
24.11.2026); für gpt-image-2, 1.5 und 1-mini wurden sie zusätzlich mit der
echten Abrechnung abgeglichen. Ändert sich die Preisliste, gelten neue Preise
beim nächsten Start automatisch auch für alle alten Läufe.

Echte Beträge: OpenAI-Dashboard → Ausgaben → Gruppieren nach „Einzelposten“
(nur pro Tag; neue Modelle lassen sich so eindeutig zuordnen).

Modelle, die OpenAI als „Deprecated“ markiert, zeigt die Seite als
„veraltet“ (`DEPRECATED` in `bench_image.py`).

## Dateien

| Datei | Inhalt |
|---|---|
| `server.py` | lokaler Webserver, Warteschlange für Läufe, Speichern, Bewertungen |
| `bench_audio.py` | Realtime-API (eigener kleiner WebSocket-Client), Spracheingabe, Audio-Preise |
| `bench_text.py` | OpenAI-Text-Aufruf (Responses-API, Streaming), Preise, Standard-Prompt |
| `bench_image.py` | OpenAI-Bild-Aufruf (Streaming), Preise, Kostenberechnung, Standard-Prompt |
| `static/index.html` | die Seite (HTML, CSS, JavaScript in einer Datei) |
| `start.command` | Doppelklick-Start für den Mac |
| `results/` | Läufe mit Bildern, `run.json` und `ratings.json` – nicht in Git |
