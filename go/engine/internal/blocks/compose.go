package blocks

import (
	"context"
	"maps"

	"engine/internal/ports"
)

// Parts is what Compose builds a text from: a text from each of its text
// inputs, and the props known so far.
type Parts struct {
	Text, Secondary string
	Props           ports.PropMap
}

// Compose builds a text from what reaches it, with no model call: each text
// on its first input is paired with the next on its second, in the order they
// came, with the latest props, and its build function makes the text from the
// three. Adventure's picture prompt is one: the image prompt and the outline
// of one reply, with what preparation made.
type Compose struct {
	name  string
	build tunable[func(Parts) string]
	// awaits are the props it builds nothing without.
	awaits []string

	in     ports.TextInput
	second ports.TextInput
	props  ports.PropsInput
	out    ports.TextBroadcast
	state  ports.StateBroadcast
}

func NewCompose(name string, build func(Parts) string) *Compose {
	return &Compose{
		name:   name,
		build:  newTunable(build),
		in:     make(ports.TextInput, 16),
		second: make(ports.TextInput, 16),
		props:  make(ports.PropsInput, 16),
	}
}

// Await has it hold its texts until each of the props is known. Props and
// texts reach it on ways of their own, so a text can overtake a prop sent
// before it. Call before Start.
func (b *Compose) Await(keys ...string) { b.awaits = append(b.awaits, keys...) }

// knows says whether every prop it awaits is among props.
func (b *Compose) knows(props ports.PropMap) bool {
	for _, key := range b.awaits {
		if _, known := props[key]; !known {
			return false
		}
	}
	return true
}

func (b *Compose) NodeName() string { return b.name }

// SetBuild changes how it builds its text, from the next one on.
func (b *Compose) SetBuild(build func(Parts) string) { b.build.set(build) }

func (b *Compose) TextInPort() chan<- string          { return b.in }
func (b *Compose) SecondaryTextInPort() chan<- string { return b.second }
func (b *Compose) PropsInPort() chan<- ports.PropMap  { return b.props }
func (b *Compose) TextOutPort() <-chan string         { return b.out.Subscribe() }

// StateOutPort reports each text it builds, so the graph view shows it work,
// however briefly.
func (b *Compose) StateOutPort() <-chan ports.State { return b.state.Subscribe() }

func (b *Compose) RequiredInputs() []ports.Kind { return []ports.Kind{ports.KindText} }

func (b *Compose) Start(ctx context.Context) {
	go func() {
		defer func() { b.out.Close(); b.state.Close() }()
		var firsts, seconds []string
		props := ports.PropMap{}
		for {
			select {
			case <-ctx.Done():
				return
			case update, open := <-b.props:
				if !open {
					return
				}
				maps.Copy(props, update)
			case text, open := <-b.in:
				if !open {
					return
				}
				firsts = append(firsts, text)
			case text, open := <-b.second:
				if !open {
					return
				}
				seconds = append(seconds, text)
			}
			// Props already waiting are the latest known, whatever order the
			// select took the inputs in.
			drained := false
			for !drained {
				select {
				case update, open := <-b.props:
					if !open {
						return
					}
					maps.Copy(props, update)
				default:
					drained = true
				}
			}
			for b.knows(props) && len(firsts) > 0 && len(seconds) > 0 {
				b.state.Send(ports.State{Node: b.name, Phase: ports.PhaseWorking})
				b.out.Send(b.build.get()(Parts{Text: firsts[0], Secondary: seconds[0], Props: maps.Clone(props)}))
				b.state.Send(ports.State{Node: b.name, Phase: ports.PhaseReady})
				firsts, seconds = firsts[1:], seconds[1:]
			}
		}
	}()
}
