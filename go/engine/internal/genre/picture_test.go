package genre

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"engine/internal/adapters"
	"engine/internal/adapters/mock"
	"engine/internal/blocks"
	"engine/internal/ports"
)

// slowPainter answers each prompt with the prompt itself, once released, so a
// test reads off a picture what it was drawn for.
type slowPainter struct{ release chan struct{} }

func (p slowPainter) Generate(ctx context.Context, ask adapters.ImageRequest) ([]byte, adapters.Usage, error) {
	select {
	case <-p.release:
	case <-ctx.Done():
		return nil, adapters.Usage{}, ctx.Err()
	}
	if strings.Contains(ask.Prompt, "[outline 3]") {
		return nil, adapters.Usage{}, errHard
	}
	return []byte(ask.Prompt), adapters.Usage{}, nil
}

// named is a finished utterance under the name it opened with.
type named struct{ name, text string }

// nextNamed reads the text stream to the end of the next utterance.
func nextNamed(t *testing.T, pieces chan string) named {
	t.Helper()
	var got named
	for {
		piece := ""
		select {
		case piece = <-pieces:
		case <-time.After(3 * time.Second):
			t.Fatalf("no utterance ended; read %+v", got)
		}
		if piece == string(ports.PieceClose) {
			return got
		}
		if name, opens := strings.CutPrefix(piece, string(ports.PieceOpen)); opens {
			got = named{name: name}
			continue
		}
		got.text += piece
	}
}

// A picture says which utterance it was drawn for, however late it comes, and
// neither a turn without a text nor one without a picture shifts another's.
func TestAdventurePicturesNameTheirScene(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	painter := slowPainter{release: make(chan struct{})}
	w := adventure(t, AdventureConfig{
		Image: painter,
		// The second action's prose fails: its outline stands, its text never comes.
		Thread: &failingOnce{fails: 6},
	})
	text, pictures := streamOf(w, "text"), streamOf(w, "image")
	turnFailed := sinkNamed(t, w, "turn-failed")
	w.Graph.Start(ctx)

	// Every scene is told before the first picture is done.
	opening := nextNamed(t, text)
	w.Say("I cross")
	first := nextNamed(t, text)
	w.Say("I fall")
	receiveLine(t, turnFailed, "the failed turn")
	w.Say("I get up")
	third := nextNamed(t, text)

	if opening.name == "" || first.name == "" || third.name == "" ||
		opening.name == first.name || first.name == third.name || opening.name == third.name {
		t.Fatalf("names: %q, %q, %q; want each its own", opening.name, first.name, third.name)
	}
	close(painter.release)

	byName := map[string]string{}
	for range 3 {
		var picture blocks.Picture
		if err := json.Unmarshal([]byte(receiveLine(t, pictures, "a picture")), &picture); err != nil {
			t.Fatal(err)
		}
		byName[picture.Name] = picture.Src
	}
	if !strings.Contains(byName[opening.name], "[outline 1]") {
		t.Errorf("the opening's picture was drawn for %q", byName[opening.name])
	}
	if got, has := byName[first.name]; has {
		t.Errorf("the scene whose picture failed got %q", got)
	}
	if !strings.Contains(byName[third.name], "[outline 6]") {
		t.Errorf("the last scene's picture was drawn for %q", byName[third.name])
	}
}

// failingOnce fails the n-th call on the thread for good.
type failingOnce struct {
	mock.Thread
	calls, fails int
}

func (f *failingOnce) Continue(ctx context.Context, turn adapters.ThreadTurn) (adapters.ThreadReply, error) {
	f.calls++
	if f.calls == f.fails {
		return adapters.ThreadReply{}, errHard
	}
	return f.Thread.Continue(ctx, turn)
}
