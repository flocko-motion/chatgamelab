package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"engine"
	"engine/api"
)

func dialLive(t *testing.T, ctx context.Context, srv *httptest.Server, id string) *websocket.Conn {
	t.Helper()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/engine/sessions/" + id + "/live"
	conn, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	conn.SetReadLimit(-1)
	t.Cleanup(func() { conn.CloseNow() })
	return conn
}

// readUntil reads a socket's text frames until one is a said line with want.
func readUntil(ctx context.Context, conn *websocket.Conn, want string) bool {
	for {
		typ, data, err := conn.Read(ctx)
		if err != nil {
			return false
		}
		if typ != websocket.MessageText {
			continue
		}
		var ev engine.SessionEvent
		if json.Unmarshal(data, &ev) == nil && ev.Stream == "said" && ev.Value == want {
			return true
		}
	}
}

// Two pages on one session, as an old tab beside a reloaded one, each get
// every event: neither takes events from the other.
func TestTwoPagesOnASessionBothGetEverything(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	session, err := engine.Launch(ctx, engine.SessionSpec{Subgenre: engine.SubgenreAdventureRounds, ID: "twice"}, mockOffers())
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	srv := newServer(t, "twice", session)

	old, reloaded := dialLive(t, ctx, srv, "twice"), dialLive(t, ctx, srv, "twice")
	// Both are subscribed once the session notes them; then the line goes in.
	for deadline := time.Now().Add(3 * time.Second); !attached(session, 2); {
		if time.Now().After(deadline) {
			t.Fatal("the pages never attached")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if err := session.Say("I knock on the door"); err != nil {
		t.Fatal(err)
	}
	for name, conn := range map[string]*websocket.Conn{"the old page": old, "the reloaded page": reloaded} {
		if !readUntil(ctx, conn, "I knock on the door") {
			t.Errorf("%s never got the player's line", name)
		}
	}
}

func attached(s *engine.Session, n int) bool {
	count := 0
	for _, e := range s.Journal() {
		if e.Source == engine.JournalClient && e.Kind == "attached" {
			count++
		}
	}
	return count >= n
}

// A session nobody has had a page open on for a while is unloaded, and the
// next request restores it from the store.
func TestAnIdleSessionIsUnloadedAndRestored(t *testing.T) {
	store := &engine.MemoryPersist{}
	var resumes atomic.Int32
	resume := func(ctx context.Context, id string) (*engine.Session, error) {
		resumes.Add(1)
		return engine.Resume(context.WithoutCancel(ctx), id, store, mockOffers(), nil)
	}
	a := api.New(api.Options{Resume: resume, UnloadAfter: 50 * time.Millisecond})
	defer a.Close()
	srv := httptest.NewServer(serve(a))
	defer srv.Close()

	first, err := engine.Launch(context.Background(), engine.SessionSpec{
		Subgenre: engine.SubgenreAdventureRounds, ID: "idle", Persist: store,
	}, mockOffers())
	if err != nil {
		t.Fatal(err)
	}
	a.Register("idle", first)

	for deadline := time.Now().Add(3 * time.Second); ; {
		resp, err := http.Get(srv.URL + "/api/engine/sessions/idle/state")
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resumes.Load() > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the idle session was never unloaded and restored")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// A session with a page open is not unloaded, however long it stays.
func TestASessionWithAPageOpenStays(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	store := &engine.MemoryPersist{}
	var resumes atomic.Int32
	resume := func(ctx context.Context, id string) (*engine.Session, error) {
		resumes.Add(1)
		return engine.Resume(context.WithoutCancel(ctx), id, store, mockOffers(), nil)
	}
	a := api.New(api.Options{Resume: resume, UnloadAfter: 50 * time.Millisecond})
	defer a.Close()
	srv := httptest.NewServer(serve(a))
	defer srv.Close()

	s, err := engine.Launch(ctx, engine.SessionSpec{Subgenre: engine.SubgenreAdventureRounds, ID: "open", Persist: store}, mockOffers())
	if err != nil {
		t.Fatal(err)
	}
	a.Register("open", s)
	dialLive(t, ctx, srv, "open")
	for deadline := time.Now().Add(3 * time.Second); !attached(s, 1); {
		if time.Now().After(deadline) {
			t.Fatal("the page never attached")
		}
		time.Sleep(5 * time.Millisecond)
	}

	time.Sleep(200 * time.Millisecond)
	resp, err := http.Get(srv.URL + "/api/engine/sessions/open/state")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resumes.Load() != 0 {
		t.Error("a session with a page open was unloaded")
	}
}

// An observer's beat is a tuning knob: set on a dev server, refused elsewhere,
// and its state shows in the block's details.
func TestTheBeatIsSetOnDevServersOnly(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	session, err := engine.Launch(ctx, engine.SessionSpec{Subgenre: engine.SubgenreNPCLive, ID: "beat", Scenario: "A bridge."}, mockOffers())
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	dev := newServer(t, "beat", session)
	resp := post(t, dev.URL+"/api/engine/sessions/beat/nodes/observer/beat", map[string]int{"ms": 2500})
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("a dev server refused the beat: %d", resp.StatusCode)
	}
	if detail, _ := session.Inspect("observer"); detail.Observer == nil || detail.Observer.BeatMs != 2500 {
		t.Errorf("the observer's details do not show the new beat: %+v", detail.Observer)
	}

	a := api.New(api.Options{})
	a.Register("beat", session)
	plain := httptest.NewServer(serve(a))
	defer plain.Close()
	resp = post(t, plain.URL+"/api/engine/sessions/beat/nodes/observer/beat", map[string]int{"ms": 1000})
	resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Error("a server that is no dev server set the beat")
	}
}

// A typed line the session does not take, as in a genre nobody types in,
// comes back by code with the line, so the page says it in the player's
// language and gives the line back; why goes along for whoever debugs.
func TestARefusedLineComesBackByCode(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	session, err := engine.Launch(ctx, engine.SessionSpec{Subgenre: engine.SubgenreDiscussionLive, ID: "early", Scenario: "A bridge."}, mockOffers())
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	srv := newServer(t, "early", session)
	conn := dialLive(t, ctx, srv, "early")

	line, _ := json.Marshal(api.LiveInput{Text: "I open the door"})
	if err := conn.Write(ctx, websocket.MessageText, line); err != nil {
		t.Fatal(err)
	}
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			t.Fatal("no error event came back")
		}
		var ev engine.SessionEvent
		if json.Unmarshal(data, &ev) != nil || ev.Stream != "error" {
			continue
		}
		var report engine.ErrorReport
		if err := json.Unmarshal([]byte(ev.Value), &report); err != nil {
			t.Fatalf("error event %q, want a report", ev.Value)
		}
		if report.Code != engine.ErrorInputRefused || report.Text != "I open the door" || report.Params["reason"] == "" {
			t.Errorf("report %+v, want input_refused with the line and why", report)
		}
		return
	}
}

// A page's socket tells the log where the game is played and on what, and a
// page that comes back is marked; the player's address on the network is not kept.
func TestAPagesSocketReachesTheLog(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	session, err := engine.Launch(ctx, engine.SessionSpec{Subgenre: engine.SubgenreAdventureRounds, ID: "page"}, mockOffers())
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	srv := newServer(t, "page", session)
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/engine/sessions/page/live"
	browser := &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {srv.URL}, "User-Agent": {"TestBrowser/1"}}}

	log := func() string {
		r, err := session.Report(ctx, "")
		if err != nil {
			t.Fatal(err)
		}
		return r.Log
	}
	for i := 1; i <= 2; i++ {
		conn, _, err := websocket.Dial(ctx, url, browser)
		if err != nil {
			t.Fatal(err)
		}
		conn.CloseNow()
		for strings.Count(log(), "  detached\n") < i {
			if ctx.Err() != nil {
				t.Fatalf("page %d never left:\n%s", i, log())
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	text := log()
	for _, want := range []string{"server: " + srv.URL, "device and browser: TestBrowser/1"} {
		if !strings.Contains(text, want) {
			t.Errorf("the log lacks %q", want)
		}
	}
	if strings.Contains(strings.ReplaceAll(text, srv.URL, ""), "127.0.0.1") {
		t.Error("the log holds the player's network address")
	}
}
