package genre

import (
	"fmt"
	"strings"
	"unicode"
)

// words is how long a text is to be, in words from and to.
type words struct{ from, to int }

func (w words) String() string { return fmt.Sprintf("%d-%d words", w.from, w.to) }

// wordsByLength is how long a text is to be at each text length.
type wordsByLength struct{ short, normal, long words }

// How long Adventure's prose is: a turn's, and the opening scene's.
var (
	turnWords    = wordsByLength{short: words{15, 30}, normal: words{40, 60}, long: words{100, 140}}
	openingWords = wordsByLength{short: words{30, 45}, normal: words{60, 90}, long: words{120, 160}}
)

// clearMiss is how far outside its words a text has to be, as a share of the
// bound it misses, for the next prompt to speak of it.
const clearMiss = 0.2

// missed is by how many words a text of count words clearly misses: above
// zero too long, below zero too short, zero near enough.
func (w words) missed(count int) int {
	switch {
	case float64(count) > float64(w.to)*(1+clearMiss):
		return count - w.to
	case float64(count) < float64(w.from)*(1-clearMiss):
		return count - w.from
	}
	return 0
}

// unspaced are the scripts written without spaces between words, so a text in
// them has no words to count.
var unspaced = []*unicode.RangeTable{
	unicode.Han, unicode.Hiragana, unicode.Katakana,
	unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar,
}

// lengthReview tells the model by how much its last narration missed the
// length its prompts ask for now, so a changed length counts at once. An
// opening of its own length is no miss, and a turn's prompt edited to ask for
// no such length has no review.
func lengthReview(openingPrompt, turnPrompt string) func(last string, first bool) string {
	for _, want := range []words{turnWords.short, turnWords.normal, turnWords.long} {
		if strings.Contains(turnPrompt, want.String()) {
			return func(last string, first bool) string {
				if first && fitsOpening(openingPrompt, last) {
					return ""
				}
				return want.review(last)
			}
		}
	}
	return nil
}

// fitsOpening is whether an opening has the length its prompt asks for.
func fitsOpening(prompt, opening string) bool {
	for _, want := range []words{openingWords.short, openingWords.normal, openingWords.long} {
		if strings.Contains(prompt, want.String()) {
			return want.review(opening) == ""
		}
	}
	return false
}

// review says by how much a text missed these words, "" for near enough.
func (w words) review(text string) string {
	if strings.ContainsFunc(text, func(r rune) bool { return unicode.In(r, unspaced...) }) {
		return ""
	}
	count := len(strings.Fields(text))
	miss, off := w.missed(count), "too many"
	if miss == 0 {
		return ""
	}
	if miss < 0 {
		miss, off = -miss, "too few"
	}
	return fmt.Sprintf("[Length] WARNING: your last text had %d words, %d %s. Write %s this time.", count, miss, off, w)
}
