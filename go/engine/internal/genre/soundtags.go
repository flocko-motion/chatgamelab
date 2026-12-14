package genre

import (
	"strings"

	"engine/internal/adapters"
	"engine/internal/blocks"
	"engine/internal/ports"
)

// PromptTranslateSounds names a live character's sounds in the game's
// language: the transcript names them in English, in square brackets,
// whatever language the character speaks.
const PromptTranslateSounds = "translate-sounds"

// translateSoundsPrompt's own words; the game's language follows them
// (languageClause).
const translateSoundsPrompt = "You are given the name of a sound a speaker makes, as the transcript of a spoken " +
	"conversation names it in square brackets, such as \"laugh\" or \"lip smack\". Name the sound in the " +
	"game's language, as such a transcript would: a word or a short phrase, a stage direction for what " +
	"the speaker does (\"laughs\"), a noun for a noise. Answer with only that name: no brackets, no " +
	"quotation marks, no explanation."

// maxSoundTag is the longest text in square brackets taken for a sound.
const maxSoundTag = 40

// soundTags finds the sounds a live voice's transcript names in square
// brackets, such as [laugh] or [lip smack]: it takes the inside of the
// brackets, which pass on as they are.
type soundTags struct{}

func (soundTags) Judge(text string) blocks.Judgement {
	open := strings.IndexByte(text, '[')
	switch {
	case open < 0:
		return blocks.Pass(len(text))
	case open > 0:
		return blocks.Pass(open)
	}
	end := strings.IndexByte(text, ']')
	if end < 0 {
		// A sound may be opening, unless what follows the bracket already
		// is none.
		if !isSound(text[1:], true) {
			return blocks.Pass(1)
		}
		return blocks.Hold()
	}
	if !isSound(text[1:end], false) {
		return blocks.Pass(1)
	}
	return blocks.Take(1, end)
}

// Tidy is the model's answer as a sound's name: its first line, without
// brackets or quotation marks; empty if that leaves nothing or too much.
func (soundTags) Tidy(reply string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(reply), "\n")
	line = strings.Trim(strings.NewReplacer("[", "", "]", "").Replace(line), " \t\"'.„“”«»")
	if line == "" || len(line) > 2*maxSoundTag {
		return ""
	}
	return line
}

// isSound is whether text in brackets names a sound: a few English words,
// letters, spaces, hyphens and apostrophes only. open is the start of one
// still arriving, which may be empty so far.
func isSound(s string, open bool) bool {
	if len(s) > maxSoundTag || (!open && strings.TrimSpace(s) == "") {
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

// translatesSounds says whether a game's sounds are named anew: in every
// language but English, which the transcript names them in, and not when
// the language is left to the model.
func translatesSounds(language string) bool {
	base, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(language)), "-")
	return base != "" && base != "en"
}

// characterSounds are the blocks naming live characters' sounds in the
// game's language, one per character; none where the game needs none.
type characterSounds struct {
	blocks   []*blocks.StreamToolCall
	language string
}

func newCharacterSounds(tool adapters.Tool, prompts Prompts, language string, names ...string) characterSounds {
	s := characterSounds{language: language}
	if !translatesSounds(language) {
		return s
	}
	for _, name := range names {
		s.blocks = append(s.blocks, blocks.NewStreamToolCall(name, tool, s.system(prompts), soundTags{}))
	}
	return s
}

func (s characterSounds) system(prompts Prompts) string {
	return prompts[PromptTranslateSounds] + languageClause(s.language)
}

// connect wires the i-th character's words to the page, through the block
// naming its sounds where there is one.
func (s characterSounds) connect(g *ports.Graph, i int, live ports.StreamOut, out ports.StreamIn) {
	if len(s.blocks) == 0 {
		g.ConnectStreamOut(live, out)
		return
	}
	g.ConnectStreamOut(live, s.blocks[i])
	g.ConnectStreamOut(s.blocks[i], out)
}

// settlePrompt gives the sound prompt its blocks, or, where there are none,
// takes it out of the game, so every prompt the game shows has its block.
func (s characterSounds) settlePrompt(w *Wiring) {
	if len(s.blocks) == 0 {
		delete(w.Prompts, PromptTranslateSounds)
		delete(w.Defaults, PromptTranslateSounds)
		return
	}
	var names []string
	for _, b := range s.blocks {
		names = append(names, b.NodeName())
	}
	w.PromptUses[PromptTranslateSounds] = PromptUse{names, func(c Current) {
		for _, b := range s.blocks {
			b.SetSystem(s.system(c.Prompts))
		}
	}}
}
