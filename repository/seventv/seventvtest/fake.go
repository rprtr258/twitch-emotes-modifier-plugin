// Package seventvtest provides a fake 7tv api+cdn server for tests, so the
// 7tv response shapes are described in exactly one place.
package seventvtest

import (
	"bytes"
	"image"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gen2brain/webp"
	"github.com/stretchr/testify/require"
)

// SolidAnimWebp encodes a small valid animated webp with one solid frame.
func SolidAnimWebp(t testing.TB) []byte {
	t.Helper()

	frame := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := 0; i < len(frame.Pix); i += 4 {
		frame.Pix[i+0] = 255
		frame.Pix[i+3] = 255
	}

	var buf bytes.Buffer
	require.NoError(t, webp.EncodeAll(&buf, &webp.WEBP{
		Image: []image.Image{frame},
		Delay: []int{100},
	}))
	return buf.Bytes()
}

// Fake spins up a 7tv api+cdn double: any twitch user resolves to one emote
// set containing the given emotes (name -> id), and every emote id downloads
// the given webp bytes.
func Fake(t testing.TB, emotes map[string]string, webpBytes []byte) *httptest.Server {
	t.Helper()

	emotesJSON := ""
	for name, id := range emotes {
		if emotesJSON != "" {
			emotesJSON += ","
		}
		emotesJSON += `{"id": "` + id + `", "name": "` + name + `"}`
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v3/users/", func(w http.ResponseWriter, _ *http.Request) {
		_, err := w.Write([]byte(`{
			"connections": [
				{"platform": "TWITCH", "emote_set": {"id": "fake-set"}},
				{"platform": "DISCORD", "emote_set": {"id": "other"}}
			]
		}`))
		require.NoError(t, err)
	})
	mux.HandleFunc("GET /v3/emote-sets/", func(w http.ResponseWriter, _ *http.Request) {
		_, err := w.Write([]byte(`{"emotes": [` + emotesJSON + `]}`))
		require.NoError(t, err)
	})
	mux.HandleFunc("GET /emote/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/webp")
		_, err := w.Write(webpBytes)
		require.NoError(t, err)
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}
