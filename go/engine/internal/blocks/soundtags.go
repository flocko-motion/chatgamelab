package blocks

import (
	"context"
	"strings"
	"sync"
	"time"

	"engine/internal/adapters"
)

// SoundTags writes the sounds a live voice's transcript names in square
// brackets, such as [laugh] or [lip smack], in the game's language. The
// provider's transcript names them in English whatever language the
// character speaks; the words around them stay as they are.
//
// A sound on the list (soundWords) is written at once; any other is asked of
// the tooling model once, and the answer is kept for every game after, so the
// same sound always reads the same.
type SoundTags struct {
	// lang is the game's language, as its BCP 47 base ("de").
	lang string
	// name is the language as the model reads it ("German").
	name string
	tool adapters.Tool
}

// NewSoundTags translates into the language of tag, which name names for the
// model; tool asks for the sounds the list lacks, and nil leaves those in
// English. Nil, with no language or English, which needs nothing.
func NewSoundTags(tag, name string, tool adapters.Tool) *SoundTags {
	base, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
	if base == "" || base == "en" {
		return nil
	}
	return &SoundTags{lang: base, name: name, tool: tool}
}

// maxSound is the longest text in brackets taken for a sound; an opened
// bracket left unclosed for longer is no sound, and shown as it is.
const maxSound = 40

// soundTimeout bounds the model's answer, as the text waits for it.
const soundTimeout = 5 * time.Second

// Pass is what of text can be shown now, its sounds in the language, and
// what to hold for the next piece: a bracket opened and not yet closed, as
// the transcript arrives in pieces. charge bills a call to the model.
func (s *SoundTags) Pass(ctx context.Context, text string, charge func(adapters.Usage)) (shown, held string) {
	var out strings.Builder
	for {
		open := strings.IndexByte(text, '[')
		if open < 0 {
			out.WriteString(text)
			return out.String(), ""
		}
		out.WriteString(text[:open])
		rest := text[open:]
		end := strings.IndexByte(rest, ']')
		if end < 0 {
			if len(rest) > maxSound+1 {
				out.WriteString(rest)
				return out.String(), ""
			}
			return out.String(), rest
		}
		out.WriteString("[" + s.word(ctx, rest[1:end], charge) + "]")
		text = rest[end+1:]
	}
}

// learned keeps what the model answered, per language and sound, for every
// game the process runs.
var learned sync.Map

func (s *SoundTags) word(ctx context.Context, sound string, charge func(adapters.Usage)) string {
	if !isSound(sound) {
		return sound
	}
	key := strings.ToLower(strings.Join(strings.Fields(sound), " "))
	if word, listed := soundWords[s.lang][key]; listed {
		return word
	}
	if word, known := learned.Load(s.lang + "\x00" + key); known {
		return word.(string)
	}
	if s.tool == nil {
		return sound
	}
	ctx, cancel := context.WithTimeout(ctx, soundTimeout)
	defer cancel()
	reply, used, err := s.tool.Query(ctx, soundPrompt+s.name+".", key)
	if used.Model != "" {
		charge(used)
	}
	word := cleanSound(reply)
	if err != nil || word == "" {
		return sound
	}
	learned.Store(s.lang+"\x00"+key, word)
	return word
}

// soundPrompt asks for one sound in the game's language, whose name follows.
const soundPrompt = "You translate a sound named in square brackets in the transcript of a spoken " +
	"conversation, such as \"laugh\" or \"lip smack\". Answer with the translation only, as such a " +
	"transcript would name it: a short stage direction for what the speaker does (\"laughs\"), a noun " +
	"for a noise. No brackets, no quotation marks, no explanation. Translate into "

// isSound is whether text in brackets names a sound: a few English words,
// letters, spaces, hyphens and apostrophes only.
func isSound(s string) bool {
	if strings.TrimSpace(s) == "" || len(s) > maxSound {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == ' ', r == '-', r == '\'':
		default:
			return false
		}
	}
	return true
}

// cleanSound is the model's answer as a sound's name: its first line, without
// brackets or quotation marks; empty if that leaves nothing or too much.
func cleanSound(reply string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(reply), "\n")
	line = strings.Trim(strings.NewReplacer("[", "", "]", "").Replace(line), " \t\"'.„“”«»")
	if line == "" || len(line) > 2*maxSound {
		return ""
	}
	return line
}

// soundWords are the sounds the transcript names most, per language, written
// at once. The model learns the rest.
var soundWords = map[string]map[string]string{
	"de": {
		"laugh":         "lacht",
		"laughs":        "lacht",
		"laughing":      "lacht",
		"laughter":      "Lachen",
		"chuckle":       "lacht leise",
		"chuckles":      "lacht leise",
		"giggle":        "kichert",
		"giggles":       "kichert",
		"sigh":          "seufzt",
		"sighs":         "seufzt",
		"lip smack":     "schmatzt",
		"lip smacking":  "schmatzt",
		"mouth noise":   "Mundgeräusch",
		"tongue click":  "schnalzt",
		"click":         "Klicken",
		"breath":        "atmet",
		"breathing":     "atmet",
		"inhale":        "atmet ein",
		"inhales":       "atmet ein",
		"exhale":        "atmet aus",
		"exhales":       "atmet aus",
		"gasp":          "schnappt nach Luft",
		"gasps":         "schnappt nach Luft",
		"cough":         "hustet",
		"coughs":        "hustet",
		"clears throat": "räuspert sich",
		"throat clear":  "räuspert sich",
		"sniff":         "schnieft",
		"sniffs":        "schnieft",
		"swallow":       "schluckt",
		"swallows":      "schluckt",
		"yawn":          "gähnt",
		"yawns":         "gähnt",
		"groan":         "stöhnt",
		"groans":        "stöhnt",
		"hum":           "summt",
		"hums":          "summt",
		"humming":       "summt",
		"whisper":       "flüstert",
		"whispers":      "flüstert",
		"whispering":    "flüstert",
		"pause":         "Pause",
		"silence":       "Stille",
		"noise":         "Geräusch",
		"music":         "Musik",
	},
}
