package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gen2brain/webp"
	"github.com/stretchr/testify/require"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository/seventv"
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository/seventv/seventvtest"
)

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Origin", "https://www.twitch.tv")
	h.ServeHTTP(w, req)
	return w
}

func TestAddonRoutes(t *testing.T) {
	t.Chdir("../..")
	h := handler(seventv.Repository{})
	for _, path := range []string{"/", "/script/addons.json?_=1", "/script/addons/twemod/script.js?_=2"} {
		w := get(h, path)
		require.Equal(t, http.StatusOK, w.Code)
		require.Contains(t, w.Body.String(), "Emote")
	}
	require.Equal(t, http.StatusNotFound, get(h, "/static/.env").Code)
	require.Equal(t, http.StatusBadRequest, get(h, "/render/no?q=hello").Code)
}

func TestAddonOrigins(t *testing.T) {
	t.Chdir("../..")
	h := handler(seventv.Repository{})
	request := func(method, path, origin string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Origin", origin)
		h.ServeHTTP(w, req)
		return w
	}
	for _, origin := range []string{"https://dashboard.twitch.tv", "https://player.twitch.tv", "null", "https://example.org"} {
		for _, path := range []string{"/script/addons.json?_=1797766170", scriptPath} {
			for method, code := range map[string]int{http.MethodGet: http.StatusOK, http.MethodOptions: http.StatusNoContent} {
				w := request(method, path, origin)
				require.Equal(t, code, w.Code)
				require.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
			}
		}
	}
	for _, origin := range []string{"https://dashboard.twitch.tv", "https://www.twitch.tv", "https://twitch.tv"} {
		w := request(http.MethodGet, "/render/no", origin)
		require.Equal(t, http.StatusBadRequest, w.Code)
		require.Equal(t, origin, w.Header().Get("Access-Control-Allow-Origin"))
	}
	for _, origin := range []string{"null", "https://nottwitch.tv", "https://twitch.tv.example.org"} {
		for _, path := range []string{"/render/42?q=Cat", "/status"} {
			require.Equal(t, http.StatusForbidden, request(http.MethodGet, path, origin).Code)
		}
	}
}

func TestTwitchDiscovery(t *testing.T) {
	t.Chdir("../..")
	h := handler(seventv.Repository{})
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/script/addons.json", nil))
	require.JSONEq(t, `{"manifest":0,"script":0}`, get(h, "/status").Body.String())
	get(h, "/script/addons.json?_=1")
	require.Regexp(t, `"manifest":[1-9][0-9]*,"script":0`, get(h, "/status").Body.String())
	get(h, "/script/addons/twemod/script.js?_=2")
	require.Regexp(t, `"script":[1-9]`, get(h, "/status").Body.String())
}

func TestRenderChannel(t *testing.T) {
	t.Chdir(t.TempDir())
	data := seventvtest.SolidAnimWebp(t)
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v3/users/twitch/42":
			_, _ = w.Write([]byte(`{"emote_set":{"emotes":[{"name":"забыл","id":"abc"},{"name":"Cat","id":"abc"},{"name":"Bad","id":"../unsafe"}]}}`))
		case "/emote/abc/4x":
			w.Header().Set("Content-Type", "image/webp")
			_, _ = w.Write(data)
		default:
			http.NotFound(w, r)
		}
	}))
	defer fake.Close()
	h := handler(seventv.Repository{APIURL: fake.URL, CDNURL: fake.URL})
	render := func(q string) *httptest.ResponseRecorder {
		return get(h, "/render/42?q="+url.QueryEscape(q))
	}
	w := render("забыл  dup revx stackx")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, "image/webp", w.Header().Get("Content-Type"))
	cfg, err := webp.DecodeConfig(bytes.NewReader(w.Body.Bytes()))
	require.NoError(t, err)
	require.Equal(t, 4, cfg.Width)
	require.Equal(t, 2, cfg.Height)

	fake.Close()
	require.Equal(t, http.StatusOK, render("Cat revx").Code)
	for q, reason := range map[string]string{
		"Cat>revx":                             "unknown channel emote",
		"Cat,Cat over":                         "unknown channel emote",
		"Cat":                                  "missing modifier",
		"Cat" + strings.Repeat(" gray", 40):    "40 tokens",
		"Bad revx":                             "unknown channel emote: Bad",
		"Missing gray":                         "unknown channel emote: Missing",
		"Cat revx!":                            "unknown channel emote: revx!",
		"Cat stackx":                           "stackx: expected emote",
		"Cat dup":                              "2 items remain",
		"Cat dup iscaley stackx":               "unequal heights on x-stack: 2 and 4",
		"999 Cat scalex":                       "scale 999",
		"Cat" + strings.Repeat(" iscalex", 11): "2048 pixels",
	} {
		response := render(q)
		require.Equal(t, http.StatusUnprocessableEntity, response.Code, q)
		require.Contains(t, response.Body.String(), reason, q)
	}
}
