// Command ffz serves the local FrankerFaceZ development manifest and renderer.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"regexp"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal/logic"
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository/seventv"
)

var (
	roomID       = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)
	twitchOrigin = regexp.MustCompile(`^https://([a-z0-9-]+\.)*twitch\.tv$`)
)

const (
	manifestPath = "/script/addons.json"
	scriptPath   = "/script/addons/twemod/script.js"
)

type channel struct {
	ids     map[string]string
	expires time.Time
}

func handler(repo seventv.Repository) http.Handler {
	mux := http.NewServeMux()
	// Opening the manifest directly in a tab must not make the connection check pass.
	var manifest, script atomic.Int64
	crossOrigin := func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		return origin != "" && origin != "https://localhost:8001"
	}
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]int64{
			"manifest": manifest.Load(),
			"script":   script.Load(),
		})
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "ffz/index.html")
	})
	for _, file := range []string{"preview.js", "worker.js", "wasm_exec.js", "twemod.wasm"} {
		mux.HandleFunc("GET /"+file, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, "_site/"+file)
		})
	}
	mux.HandleFunc("GET "+manifestPath, func(w http.ResponseWriter, r *http.Request) {
		if crossOrigin(r) {
			manifest.Store(time.Now().UnixMilli())
		}
		http.ServeFile(w, r, "ffz/addons.json")
	})
	mux.HandleFunc("GET "+scriptPath, func(w http.ResponseWriter, r *http.Request) {
		if crossOrigin(r) {
			script.Store(time.Now().UnixMilli())
		}
		http.ServeFile(w, r, "ffz/script.js")
	})

	// Serialize WebP writes and keep peak memory bounded in busy chats.
	rendering := make(chan struct{}, 1)
	channels := make(map[string]channel)
	mux.HandleFunc("GET /render/{room}", func(w http.ResponseWriter, r *http.Request) {
		room, query := r.PathValue("room"), r.URL.Query().Get("q")
		if !roomID.MatchString(room) {
			http.Error(w, "expected a numeric Twitch channel ID", http.StatusBadRequest)
			return
		}
		if query == "" || utf8.RuneCountInString(query) > 256 {
			http.Error(w, "enter a combination between 1 and 256 characters", http.StatusBadRequest)
			return
		}
		select {
		case rendering <- struct{}{}:
			defer func() { <-rendering }()
		case <-r.Context().Done():
			return
		}

		ch := channels[room]
		if time.Now().After(ch.expires) {
			ids, err := repo.TwitchEmotes(room)
			if err != nil {
				log.Print(err)
				http.Error(w, "7TV channel unavailable", http.StatusBadGateway)
				return
			}
			ch = channel{ids: ids, expires: time.Now().Add(10 * time.Minute)}
			if len(channels) >= 32 {
				clear(channels)
			}
			channels[room] = ch
		}

		id, err := logic.RenderChat(repo, ch.ids, query)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		w.Header().Set("Cache-Control", "private, max-age=600")
		w.Header().Set("Content-Type", "image/webp")
		http.ServeFile(w, r, id+".webp")
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		// FFZ can discover these two public files from any userscript context.
		// Keep the renderer and connection status restricted to Twitch and localhost.
		switch {
		case r.URL.Path == manifestPath || r.URL.Path == scriptPath:
			w.Header().Set("Access-Control-Allow-Origin", "*")
		case crossOrigin(r) && !twitchOrigin.MatchString(origin):
			http.Error(w, "unexpected origin", http.StatusForbidden)
			return
		default:
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET")
			w.Header().Set("Access-Control-Allow-Private-Network", "true")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func main() {
	if len(os.Args) != 3 {
		log.Fatal("run make dev to create a localhost certificate and start FFZ development")
	}
	server := &http.Server{
		Addr:              "127.0.0.1:8001",
		Handler:           handler(seventv.Repository{}),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Print("Emote Combinations: https://localhost:8001/")
	log.Fatal(server.ListenAndServeTLS(os.Args[1], os.Args[2]))
}
