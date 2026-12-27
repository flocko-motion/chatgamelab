package engine

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"engine/internal/ports"
)

// errorTold is what the transcript says for an error the player was told of.
var errorTold = map[ErrorCode]string{
	ErrorTurnFailed:      "The turn failed; the player could send it again.",
	ErrorImageFailed:     "A picture could not be made.",
	ErrorVoiceFailed:     "Nothing came through of what the player said.",
	ErrorFeaturesReduced: "A feature was no longer available",
	ErrorEquipFailed:     "The game's models could not be used",
	ErrorTierLowered:     "The game went on at a lower quality tier",
	ErrorInputRefused:    "The player's line was not taken",
}

func transcriptText(spec SessionSpec, events []SessionEvent, open []SessionEvent) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ChatGameLab transcript\nSession: %s\n", PublicSessionID(spec.ID))
	if spec.Title != "" {
		fmt.Fprintf(&b, "Game: %s\n", spec.Title)
	}
	b.WriteString("\nWhat the player saw in one game session, in order.\n")

	first, second := "Game", ""
	switch spec.Genre {
	case GenreNPC:
		first = "Character"
	case GenreDiscussion:
		first, second = "Character A", "Character B"
	}
	say := func(who, text, end string) {
		if text != "" {
			fmt.Fprintf(&b, "\n%s:\n%s%s\n", who, strings.TrimSpace(text), end)
		}
	}
	note := func(format string, args ...any) { fmt.Fprintf(&b, "\n["+format+"]\n", args...) }

	line := func(e SessionEvent, end string) {
		switch e.Stream {
		case "text":
			if _, opens := ports.Piece(e.Value).Opens(); opens {
				return
			}
			say(first, e.Value, end)
		case "text-b":
			say(second, e.Value, end)
		case "said":
			say("Player", e.Value, end)
		case "cast":
			cast := readProps(e.Value)
			if cast["nameA"] != "" && cast["nameB"] != "" {
				first, second = cast["nameA"], cast["nameB"]
			}
		case "image":
			note("Picture")
		case "error":
			var report ErrorReport
			if json.Unmarshal([]byte(e.Value), &report) != nil {
				return
			}
			told, known := errorTold[report.Code]
			if !known {
				told = "An error the game went on after: " + string(report.Code)
			}
			switch report.Code {
			case ErrorFeaturesReduced, ErrorEquipFailed, ErrorInputRefused:
				told += ": " + report.Text
			case ErrorTierLowered:
				told += ": " + report.Params["from"] + " → " + report.Params["to"]
			}
			note("%s", told)
		case StreamOver:
			if OverReason(e.Value) == OverContentPolicy {
				note("The game is over: the AI provider's safety filter ended it.")
			} else {
				note("The game is over: %s", e.Value)
			}
		}
	}

	shown, over := "", []SessionEvent(nil)
	for _, e := range events {
		switch e.Stream {
		case StreamOver:
			// Its last line, whatever was still on its way.
			over = append(over, e)
		case "props":
			// The page shows the status all along; the transcript its changes.
			if status := statusLine(spec, readProps(e.Value)); status != "" && status != shown {
				shown = status
				note("Status: %s", status)
			}
		default:
			line(e, "")
		}
	}
	for _, e := range open {
		line(e, " …")
	}
	for _, e := range over {
		line(e, "")
	}
	return b.String()
}

// statusLine is the status fields as the player reads them.
func statusLine(spec SessionSpec, props map[string]string) string {
	var fields []string
	for _, name := range slices.Sorted(maps.Keys(props)) {
		label := name
		if translated := spec.StatusLabels[name]; translated != "" {
			label = translated
		}
		fields = append(fields, label+": "+props[name])
	}
	return strings.Join(fields, ", ")
}
