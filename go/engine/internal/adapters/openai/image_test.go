package openai

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"engine/internal/adapters"
)

// cutOff promises more of a reply than it sends, as a connection that drops
// partway does.
func cutOff(w http.ResponseWriter, part string) {
	w.Header().Set("Content-Length", "1000")
	_, _ = w.Write([]byte(part))
}

// A picture lost on its way may come through on a retry; a prompt refused is
// refused again.
func TestImageFailuresThatMayPass(t *testing.T) {
	for name, tc := range map[string]struct {
		answer    http.HandlerFunc
		transient bool
	}{
		"a body cut off partway": {
			func(w http.ResponseWriter, _ *http.Request) { cutOff(w, `{"data":[{"b64_json":"aGVs`) }, true,
		},
		"no picture in the reply": {
			func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"data":[]}`)) }, true,
		},
		"a refused prompt": {
			func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, `{"error":{"code":"moderation_blocked"}}`, http.StatusBadRequest)
			}, false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(tc.answer)
			defer srv.Close()
			old := imagesURL
			imagesURL = srv.URL
			defer func() { imagesURL = old }()

			image := NewImage(func(context.Context) (string, error) { return "k", nil }, "gpt-test", "", "")
			_, _, err := image.Generate(context.Background(), adapters.ImageRequest{Prompt: "a bridge"})
			if err == nil {
				t.Fatal("no error")
			}
			if got := errors.Is(err, adapters.ErrTransient); got != tc.transient {
				t.Errorf("transient = %v, want %v: %v", got, tc.transient, err)
			}
		})
	}
}
