package engine

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"

	"engine/internal/ports"
)

// Report is a session as two texts, for whoever reads a feedback or looks
// into a fault. Neither holds what would let its reader play on or pay with
// the key.
type Report struct {
	// Transcript is what the player saw, in order.
	Transcript string
	// Log is everything that happened, block by block, headed by the details
	// a developer needs. It holds the game's texts and every prompt, so it is
	// not for the player.
	Log string
}

// Report answers the session's transcript and log as they stand now, read
// from the store, so they reach back before a restart. The log names version,
// the release of the app that embeds the engine.
func (s *Session) Report(ctx context.Context, version string) (Report, error) {
	// The history stands still meanwhile, so a reply closing now is read either
	// as stored or as still open.
	var events []SessionEvent
	s.logMu.Lock()
	streaming := s.recorder.unfinished()
	unfinished, err := s.wires.read(ctx, func() (err error) {
		events, err = s.spec.Persist.LoadHistory(ctx, s.spec.ID)
		return err
	})
	s.logMu.Unlock()
	if err != nil {
		return Report{}, fmt.Errorf("read the session's record: %w", err)
	}
	lines := append(readRecord(events), unfinished...)
	// An utterance is written down once it is known to be over; it stands
	// where its last word came.
	slices.SortStableFunc(lines, func(a, b recordLine) int { return a.At.Compare(b.At) })

	s.mu.Lock()
	spec, settled := s.spec, s.settled
	pushToTalk := s.pushToTalk
	if settled == nil {
		// A game that is over is read back without settling.
		fitted := spec.opening(s.offers)
		settled = &fitted
	}
	settlement := *settled
	s.mu.Unlock()

	settlement.offer.Keys = s.keys.watch(settlement.offer.Keys)
	short := readKey(ctx, settlement.offer)
	// Blotted out again here, for the texts that are no lines of the recorder's;
	// the session's ID too, as a player may have pasted the game's address.
	hash := PublicSessionID(spec.ID)
	ids := strings.NewReplacer(spec.ID, hash, strings.ToUpper(spec.ID), hash)
	public := func(text string) string { return ids.Replace(s.keys.blot(text)) }
	return Report{
		Transcript: public(transcriptText(spec, events, streaming)),
		Log:        public(logText(spec, settlement, version, short, pushToTalk, lines)),
	}, nil
}

// PublicSessionID names a session to readers who may not play it: a hash of
// its ID, since whoever holds the ID itself can open the session and play on.
// It is a UUID, the same for the same session.
func PublicSessionID(sessionID string) string {
	data := []byte(sessionID)
	if id, err := uuid.Parse(sessionID); err == nil {
		data = id[:]
	}
	return uuid.NewHash(sha256.New(), uuid.Nil, data, 8).String()
}

// readKey is what a reader may see of the key that pays.
func readKey(ctx context.Context, offer Offer) string {
	if offer.Keys == nil {
		return "none"
	}
	key, err := offer.Keys(ctx)
	if err != nil {
		return "unreadable"
	}
	return shortKey(key)
}

// shortKey is enough of a key to recognise it and too little to use it: the
// provider's prefix, as "sk-", and the last four characters.
func shortKey(key string) string {
	const shown = 4
	if len(key) < 4*shown {
		return "…"
	}
	prefix, _, found := strings.Cut(key, "-")
	if !found || len(prefix) > shown {
		prefix = ""
	} else {
		prefix += "-"
	}
	return prefix + "…" + key[len(key)-shown:]
}

// debugDetails is the log's header, written as YAML.
type debugDetails struct {
	Version    string            `yaml:"version"`
	GameID     string            `yaml:"game id"`
	Started    string            `yaml:"started"`
	Server     string            `yaml:"server"`
	Device     string            `yaml:"device and browser"`
	Platform   Platform          `yaml:"platform"`
	Tier       Tier              `yaml:"tier"`
	Models     map[string]string `yaml:"models"`
	Key        keyDetails        `yaml:"api key"`
	Settings   settingDetails    `yaml:"settings"`
	Youth      youthDetails      `yaml:"youth protection"`
	Definition *yaml.Node        `yaml:"game as played"`
}

type keyDetails struct {
	Name string `yaml:"name"`
	Key  string `yaml:"key"`
}

type settingDetails struct {
	Language   string     `yaml:"language"`
	TextLength TextLength `yaml:"text length"`
	TextStyle  TextStyle  `yaml:"language style"`
	Mode       Mode       `yaml:"mode"`
	Images     bool       `yaml:"images"`
	Narration  bool       `yaml:"replies spoken"`
	VoiceInput bool       `yaml:"voice input"`
	Live       bool       `yaml:"live voice"`
	PushToTalk bool       `yaml:"push to talk"`
}

type youthDetails struct {
	Level  string `yaml:"level"`
	Source string `yaml:"set by,omitempty"`
	Edited bool   `yaml:"edited during play"`
	Rule   string `yaml:"rule"`
}

const unknown = "unknown"

func detailsOf(spec SessionSpec, settled settlement, version, shortKey string, pushToTalk bool, lines []recordLine) debugDetails {
	d := debugDetails{
		Version: orUnknown(version), GameID: orUnknown(spec.GameID), Started: spec.StartedAt.UTC().Format(time.RFC3339),
		Server: unknown, Device: unknown,
		Platform: settled.offer.Platform, Tier: settled.Tier.Normal(), Models: map[string]string{},
		Key: keyDetails{Name: orUnknown(settled.offer.KeyName), Key: shortKey},
		Settings: settingDetails{
			Language: orUnknown(spec.Language), TextLength: spec.text().Length, TextStyle: spec.text().Style, Mode: spec.Subgenre.Mode(), Images: settled.Toggles.Images,
			Narration: settled.Toggles.AudioOut, VoiceInput: settled.Toggles.AudioIn, Live: spec.Subgenre.Mode() == ModeLive,
			PushToTalk: pushToTalk,
		},
		Youth: youthDetails{Level: "none", Edited: spec.GuardrailEdit != nil, Rule: spec.guardrail()},
	}
	if source := spec.GuardrailSource; source != nil {
		d.Youth.Level, d.Youth.Source = source.Level, source.Name
	} else if d.Youth.Rule != "" {
		d.Youth.Level = unknown
	}
	// The page that played last.
	for _, l := range lines {
		if l.Kind == lineAttached && l.Page != nil {
			d.Server, d.Device = orUnknown(l.Page.Server), orUnknown(l.Page.Device)
		}
	}
	if entry, ok := catalogueEntry(settled.offer.Platform); ok {
		if models, err := entry.Models(settled.Tier); err == nil {
			for task, model := range models {
				d.Models[string(task)] = model.Name
			}
		}
	}
	d.Definition = definition(spec)
	return d
}

func orUnknown(s string) string {
	if s == "" {
		return unknown
	}
	return s
}

// definition is the game as fixed in the session: the whole spec, so a field
// added to it is here too, without what the header says elsewhere.
func definition(spec SessionSpec) *yaml.Node {
	spec.ID, spec.GameID, spec.StartedAt, spec.Language, spec.Preference = "", "", time.Time{}, "", nil
	spec.Text, spec.TextDefault = Text{}, Text{}
	spec.Guardrail, spec.GuardrailSource, spec.GuardrailEdit = "", nil, nil
	blob, err := json.Marshal(spec)
	if err != nil {
		return nil
	}
	// JSON is YAML; without its quotes and braces it reads as text.
	var doc yaml.Node
	if yaml.Unmarshal(blob, &doc) != nil || len(doc.Content) == 0 {
		return nil
	}
	var plain func(*yaml.Node)
	plain = func(n *yaml.Node) {
		n.Style = 0
		for _, child := range n.Content {
			plain(child)
		}
	}
	plain(doc.Content[0])
	return doc.Content[0]
}

// explained is a word the log uses and what it means.
type explained struct{ word, meaning string }

// The legend's words, beside the code that writes them.
var (
	lineLegend = []explained{
		{string(lineLaunched), "the session began"},
		{string(lineResumed), "the session was taken up again from the store, after a server restart or a while with no page open; what was under way just before may be missing"},
		{string(lineAttached), "a page opened the session: the start, a reload, a second tab or a connection that came back"},
		{string(lineDetached), "a page left the session: closed, reloaded or cut off"},
		{string(lineMessage), "sender → receiver (wire): one value passed from block to block, with its content below"},
		{string(lineUtterance), "sender → receiver (wire): streamed text, one line for all its pieces, from the first to the last"},
		{string(linePrompt), "block → model: what a block sent a model, whole, in labelled parts; on a continued thread only what is new, as the provider holds what earlier prompts sent"},
		{string(lineReply), "model → block: what came back, from the call to the answer, with the model's name, or why it failed"},
	}
	wireLegend = []explained{
		{ports.KindText.String(), "whole text"},
		{ports.KindStream.String(), "text as it is written, piece by piece"},
		{ports.KindTranscript.String(), "what is said in a live conversation, with the speaker"},
		{ports.KindInjection.String(), "text put into a live conversation from the side, with its kind"},
		{ports.KindProps.String(), "named values, such as the status fields"},
		{ports.KindState.String(), "what a block is doing: working or ready"},
		{ports.KindFailure.String(), "a call that failed for good, with the reason and its input"},
		{ports.KindImage.String(), "a picture, by its size"},
	}
	endLegend = []explained{
		{endDropped, "the text was withdrawn, as when a call is made again"},
		{endUnfinished, "still being said when the log was taken or the session closed"},
	}
)

func explain(b *strings.Builder, title string, words []explained) {
	b.WriteString(title + "\n")
	for _, w := range words {
		fmt.Fprintf(b, "  %-11s %s\n", w.word, w.meaning)
	}
}

const lineTime = "2006-01-02 15:04:05.000"

func logText(spec SessionSpec, settled settlement, version, shortKey string, pushToTalk bool, lines []recordLine) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ChatGameLab log\nSession: %s\n\n", PublicSessionID(spec.ID))
	b.WriteString("Everything that happened in one game session, block by block, for debugging.\n")
	b.WriteString("What the player saw is in the transcript of the same session.\n\n== Details ==\n")
	details, err := yaml.Marshal(detailsOf(spec, settled, version, shortKey, pushToTalk, lines))
	if err != nil {
		details = []byte("unreadable: " + err.Error() + "\n")
	}
	b.Write(details)

	b.WriteString("\n== Legend ==\n")
	b.WriteString("Each line is a time (UTC), or a start and an end, then its kind; what it carried stands indented below.\n")
	b.WriteString("Lines stand in the order of their times, an utterance or a reply at its end. Audio is left out.\n")
	explain(&b, "Kinds of line:", lineLegend)
	explain(&b, "Kinds of wire, in brackets, with the input's name where it has one:", wireLegend)
	explain(&b, "Marks on an utterance, in square brackets:", endLegend)

	b.WriteString("\n== Timeline ==\n")
	for _, l := range lines {
		l.write(&b)
	}
	return b.String()
}

func (l recordLine) write(b *strings.Builder) {
	if l.Began.IsZero() {
		b.WriteString(l.At.Format(lineTime))
	} else {
		b.WriteString(l.Began.Format(lineTime) + " – " + l.At.Format("15:04:05.000"))
	}
	b.WriteString("  " + string(l.Kind))
	if route := l.route(); route != "" {
		b.WriteString("  " + route)
	}
	if l.Model != "" {
		b.WriteString(", " + l.Model)
	}
	if l.End != "" {
		b.WriteString(" [" + l.End + "]")
	}
	b.WriteString("\n")
	for _, part := range l.Parts {
		if part.Label != "" {
			b.WriteString("    [" + part.Label + "]\n")
		}
		indent(b, part.Text)
	}
	if l.Page != nil && l.Page.Device != "" {
		indent(b, l.Page.Device)
	}
}

func indent(b *strings.Builder, text string) {
	if text == "" {
		text = "(empty)"
	}
	for line := range strings.Lines(text) {
		b.WriteString("    " + strings.TrimRight(line, "\r\n") + "\n")
	}
}
