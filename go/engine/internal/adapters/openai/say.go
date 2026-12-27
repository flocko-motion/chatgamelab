package openai

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"engine/internal/adapters"
)

// LiveSocketURL is GPT-Live's primary WebSocket, where the server sends and
// receives the audio itself; a variable so a test can point it at a fake.
var LiveSocketURL = "wss://api.openai.com/v1/live/sessions"

// A line is taken as said once the voice has been quiet for sayQuiet after
// it began: GPT-Live sends no event when its audio is done, and streams
// silence while it says nothing. sayLimit bounds the whole call, sayFinish the
// wait for the final usage after closing. sayInput is how much silence goes in
// at a time: the voice speaks only while it receives audio.
const (
	sayQuiet  = 1200 * time.Millisecond
	sayLimit  = 30 * time.Second
	sayFinish = 5 * time.Second
	sayInput  = 100 * time.Millisecond
)

// soundLevel is the loudness (RMS of 16-bit samples) above which a chunk of
// audio holds a voice rather than silence.
const soundLevel = 60

// sounds reports whether a chunk of 16-bit PCM holds more than silence.
func sounds(pcm []byte) bool {
	var sum float64
	n := len(pcm) / 2
	for i := range n {
		s := float64(int16(binary.LittleEndian.Uint16(pcm[2*i:])))
		sum += s * s
	}
	return n > 0 && sum/float64(n) > soundLevel*soundLevel
}

// Say has a GPT-Live voice say one line, over the primary WebSocket, and
// answers its audio as PCM at adapters.SayRate. A voice made from a
// description speaks only in GPT-Live, so its sample is spoken here.
// GPT-Live has no verbatim mode: the line goes in as an instruction to say
// it exactly, which it follows closely.
func (l *Live) Say(ctx context.Context, req adapters.SayRequest) ([]byte, adapters.Usage, error) {
	used := adapters.Usage{Model: l.model}
	key, err := l.keys(ctx)
	if err != nil {
		return nil, used, fmt.Errorf("resolve api key: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, sayLimit)
	defer cancel()

	ws, resp, err := websocket.Dial(ctx, LiveSocketURL, &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": {"Bearer " + key}},
	})
	if err != nil {
		if resp != nil {
			return nil, used, adapters.StatusError("open gpt-live socket", resp, err.Error())
		}
		return nil, used, adapters.Transient("open gpt-live socket", err)
	}
	defer ws.CloseNow()
	ws.SetReadLimit(-1)

	// A reader of its own: a read whose context ends closes the socket, and
	// the quiet that ends the line is a timer, not a read's deadline.
	events := make(chan serverEvent, 64)
	go func() {
		defer close(events)
		for {
			_, raw, err := ws.Read(ctx)
			if err != nil {
				return
			}
			var ev serverEvent
			if json.Unmarshal(raw, &ev) != nil {
				continue
			}
			select {
			case events <- ev:
			case <-ctx.Done():
				return
			}
		}
	}()
	send := func(msg map[string]any) error {
		b, err := json.Marshal(msg)
		if err != nil {
			return err
		}
		return ws.Write(ctx, websocket.MessageText, b)
	}

	voice := req.Voice
	if voice == "" {
		voice = DefaultVoice
	}
	if err := send(map[string]any{
		"type":     "session.start",
		"event_id": "say-start",
		"session": map[string]any{
			"model":        l.model,
			"instructions": req.Instructions,
			"audio": map[string]any{
				"format": map[string]any{"type": "audio/pcm", "rate": adapters.SayRate},
				"output": map[string]any{"voice": voiceField(voice)},
			},
		},
	}); err != nil {
		return nil, used, adapters.Transient("start gpt-live session", err)
	}

	// The voice speaks only while it hears something, so silence goes in until
	// the line is said. It stops by a channel, as a write whose context ends
	// closes the socket.
	said := make(chan struct{})
	defer close(said)
	listen := func() {
		silence := base64.StdEncoding.EncodeToString(make([]byte, 2*adapters.SayRate*int(sayInput/time.Millisecond)/1000))
		tick := time.NewTicker(sayInput)
		defer tick.Stop()
		for {
			if send(map[string]any{"type": "session.input_audio.append", "audio": silence}) != nil {
				return
			}
			select {
			case <-said:
				return
			case <-tick.C:
			}
		}
	}

	// pcm is the line from its first sound to its last; pause the silence
	// since, which belongs to the line only if the voice goes on.
	var pcm, pause []byte
	asked := false
	var quiet <-chan time.Time
loop:
	for {
		select {
		case <-ctx.Done():
			if len(pcm) > 0 {
				break loop
			}
			return nil, used, adapters.Transient("gpt-live said nothing", ctx.Err())
		case <-quiet:
			break loop
		case ev, open := <-events:
			if !open {
				if len(pcm) > 0 {
					break loop
				}
				return nil, used, adapters.Transient("gpt-live closed the socket", fmt.Errorf("before the line was said"))
			}
			switch ev.Type {
			case "session.started":
				if asked {
					continue
				}
				asked = true
				go listen()
				if err := send(map[string]any{
					"type":          "session.instructions.append",
					"event_id":      "say-line",
					"delegation_id": nil,
					"content":       "Immediately say the following exactly and in full, then stay silent:\n" + req.Line,
				}); err != nil {
					return nil, used, adapters.Transient("ask gpt-live to speak", err)
				}
			case "session.output_audio.delta":
				raw, err := base64.StdEncoding.DecodeString(ev.Delta)
				if err != nil {
					continue
				}
				if sounds(raw) {
					pcm = append(append(pcm, pause...), raw...)
					pause = nil
					quiet = time.After(sayQuiet)
				} else if len(pcm) > 0 {
					pause = append(pause, raw...)
				}
			case "session.usage.updated":
				// Cumulative: the latest is the total.
				used.AudioSeconds = ev.Usage.Seconds
			case "session.closed":
				used.AudioSeconds = max(used.AudioSeconds, ev.Usage.Seconds)
				break loop
			case "error":
				return nil, used, conversationError(ev.Error.Code, ev.Error.Message)
			}
		}
	}

	// Closing waits for the final usage, so the call is billed in full.
	if send(map[string]any{"type": "session.close"}) == nil {
		finish := time.After(sayFinish)
	closing:
		for {
			select {
			case <-finish:
				break closing
			case <-ctx.Done():
				break closing
			case ev, open := <-events:
				if !open {
					break closing
				}
				if ev.Type == "session.usage.updated" || ev.Type == "session.closed" {
					used.AudioSeconds = max(used.AudioSeconds, ev.Usage.Seconds)
				}
				if ev.Type == "session.closed" {
					break closing
				}
			}
		}
	}
	_ = ws.Close(websocket.StatusNormalClosure, "")
	return pcm, used, nil
}
