// package: testutil / the words for playing
// type:    logic
// job:     creating and playing sessions on the engine's routes as any caller does (an account's bearer token, a browser's session cookie, a guest without credentials), and the platform's lists of sessions
// limits:  session words only; the session stream and the WebSocket aren't spoken here
package testutil

import (
	"fmt"
	"time"

	"cgl/apiclient"

	"github.com/google/uuid"
)

// NewSession is what a session is created from: a game, or a share link.
type NewSession struct {
	game, share, language, once string
	hostPlayer, hostRequest     string
	mode                        string
	offer                       string
	wish                        *apiclient.Wish
	text                        *apiclient.TextChange
	pageText                    *apiclient.Text
}

// ForGame creates a session of a game.
func ForGame(gameID string) NewSession { return NewSession{game: gameID} }

// ForShare creates a session from a share link's token.
func ForShare(token string) NewSession { return NewSession{share: token} }

// FromHost names the host page's visitor and request, as the playback-engine
// embedded on a verified page sends them.
func (n NewSession) FromHost(player, request string) NewSession {
	n.hostPlayer, n.hostRequest = player, request
	return n
}

// InLanguage plays the session in a language.
func (n NewSession) InLanguage(language string) NewSession { n.language = language; return n }

// InMode asks to play live or in rounds, for a game whose genre plays both.
func (n NewSession) InMode(mode string) NewSession { n.mode = mode; return n }

// PaidBy wishes for the key share with that offer ID to pay, as the start
// panel names it.
func (n NewSession) PaidBy(offer string) NewSession { n.offer = offer; return n }

// AtTier wishes for a tier: low, medium or high.
func (n NewSession) AtTier(tier string) NewSession {
	t := apiclient.Tier(tier)
	n.wish = withWish(n.wish)
	n.wish.Tier = &t
	return n
}

// WithImages wishes for pictures on or off.
func (n NewSession) WithImages(on bool) NewSession {
	n.wish = withWish(n.wish)
	n.wish.Images = &on
	return n
}

// WithSound wishes for sound on or off.
func (n NewSession) WithSound(on bool) NewSession {
	n.wish = withWish(n.wish)
	n.wish.Sound = &on
	return n
}

// Telling chooses a text length and style with the start, as the start panel
// does; nil leaves one as it is.
func (n NewSession) Telling(length, style *string) NewSession {
	n.text = &apiclient.TextChange{Length: (*apiclient.TextLength)(length), Style: (*apiclient.TextStyle)(style)}
	return n
}

// OnAPageTelling starts on a page whose snippet sets a text length and style.
func (n NewSession) OnAPageTelling(length, style string) NewSession {
	n.pageText = &apiclient.Text{Length: (*apiclient.TextLength)(&length), Style: (*apiclient.TextStyle)(&style)}
	return n
}

func withWish(w *apiclient.Wish) *apiclient.Wish {
	if w == nil {
		return &apiclient.Wish{}
	}
	copied := *w
	return &copied
}

// Once sends a one-time key; without one, every creation gets a fresh key.
func (n NewSession) Once(key string) NewSession { n.once = key; return n }

func (n NewSession) request() apiclient.CreateRequest {
	req := apiclient.CreateRequest{Once: n.once}
	if req.Once == "" {
		req.Once = uuid.NewString()
	}
	if n.game != "" {
		req.Game = &n.game
	}
	if n.share != "" {
		req.Share = &n.share
	}
	if n.language != "" {
		req.Language = &n.language
	}
	if n.hostPlayer != "" {
		req.Player = &n.hostPlayer
	}
	if n.hostRequest != "" {
		req.Request = &n.hostRequest
	}
	if n.mode != "" {
		mode := apiclient.Mode(n.mode)
		req.Mode = &mode
	}
	if n.offer != "" {
		req.Offer = &n.offer
	}
	req.Wish = n.wish
	req.Text, req.TextDefault = n.text, n.pageText
	return req
}

// GamePlayOptions is what the caller may pick before starting a game: the
// keys that can pay, the default first.
func (c caller) GamePlayOptions(gameID string) (PlayOptions, error) {
	return decode[PlayOptions](c.api.GetApiGamesIdPlayOptionsWithResponse(ctx(), gameID))
}

// SharePlayOptions is what the caller may pick before starting a game
// through a share link.
func (c caller) SharePlayOptions(token string) (PlayOptions, error) {
	return decode[PlayOptions](c.api.GetApiPlayTokenOptionsWithResponse(ctx(), token))
}

// CreateSession creates a session, as the caller's playback-engine does, and
// answers its id.
func (c caller) CreateSession(n NewSession) (string, error) {
	resp, err := decode[apiclient.CreateResponse](c.api.PostApiEngineSessionsWithResponse(ctx(), n.request()))
	return resp.Id, err
}

// SessionState is a session's state.
func (c caller) SessionState(sessionID string) (Snapshot, error) {
	return decode[Snapshot](c.api.GetApiEngineSessionsIdStateWithResponse(ctx(), sessionID))
}

// SettledState is a session's state once it reports what it runs on;
// an error when it has not within a few seconds.
func (c caller) SettledState(sessionID string) (Snapshot, error) {
	deadline := time.Now().Add(5 * time.Second)
	for {
		state, err := c.SessionState(sessionID)
		if err != nil || state.Settled != nil {
			return state, err
		}
		if time.Now().After(deadline) {
			return state, fmt.Errorf("session %s never settled", sessionID)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// SessionLog is a session's transcript and log, as a dev server hands them to
// a developer.
func (c caller) SessionLog(sessionID string) (SessionTexts, error) {
	return decode[SessionTexts](c.api.GetApiSessionsIdLogWithResponse(ctx(), sessionID))
}

// SessionTopology is the shape of a session's game.
func (c caller) SessionTopology(sessionID string) (Topology, error) {
	return decode[Topology](c.api.GetApiEngineSessionsIdTopologyWithResponse(ctx(), sessionID))
}

// SessionHistory is what has happened in a session.
func (c caller) SessionHistory(sessionID string) ([]SessionEvent, error) {
	return decode[[]SessionEvent](c.api.GetApiEngineSessionsIdHistoryWithResponse(ctx(), sessionID))
}

// SessionJournal is what happened in a session, as its journal holds it.
func (c caller) SessionJournal(sessionID string) ([]JournalEntry, error) {
	return decode[[]JournalEntry](c.api.GetApiEngineSessionsIdJournalWithResponse(ctx(), sessionID))
}

// Say sends the player's text into a session.
func (c caller) Say(sessionID, text string) error {
	return done(c.api.PostApiEngineSessionsIdInputWithResponse(ctx(), sessionID, apiclient.InputRequest{Text: &text}))
}

// ListSessions is the caller's sessions.
func (c caller) ListSessions() ([]UserSession, error) {
	return decode[[]UserSession](c.api.GetApiSessionsWithResponse(ctx(), &apiclient.GetApiSessionsParams{}))
}

// GetGameSessions is the caller's own sessions of a game.
func (c caller) GetGameSessions(gameID string) ([]GameSession, error) {
	return decode[[]GameSession](c.api.GetApiGamesIdSessionsWithResponse(ctx(), gameID))
}

// DeleteSession deletes one of the caller's sessions.
func (c caller) DeleteSession(sessionID string) error {
	return done(c.api.DeleteApiSessionsIdWithResponse(ctx(), sessionID))
}

// ChangeText changes how long and in which style a session tells, during
// play; nil leaves one as it is, "" ends the player's choice.
func (c caller) ChangeText(sessionID string, length, style *string) (SessionText, error) {
	return decode[SessionText](c.api.PutApiEngineSessionsIdTextWithResponse(ctx(), sessionID, apiclient.TextRequest{
		Length: (*apiclient.TextLength)(length), Style: (*apiclient.TextStyle)(style),
	}))
}

// SessionPrompts are the prompts a session runs on, by name.
func (c caller) SessionPrompts(sessionID string) (map[string]string, error) {
	return decode[map[string]string](c.api.GetApiEngineSessionsIdPromptsWithResponse(ctx(), sessionID))
}
