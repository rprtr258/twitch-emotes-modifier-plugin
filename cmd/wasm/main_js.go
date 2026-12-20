// Command wasm runs a single preview inside a browser worker.
package main

import (
	"os"
	"syscall/js"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal/logic"
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository/seventv"
)

func main() {
	room, query := os.Args[1], os.Args[2]
	repo := seventv.Repository{}
	ids, err := repo.TwitchEmotes(room)
	if err != nil {
		js.Global().Call("postMessage", map[string]any{"error": err.Error()})
		return
	}
	js.Global().Call("postMessage", map[string]any{"status": "Rendering…"})
	data, err := logic.RenderPreview(repo, ids, query)
	if err != nil {
		js.Global().Call("postMessage", map[string]any{"error": err.Error()})
		return
	}
	result := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(result, data)
	js.Global().Call("postMessage", map[string]any{"webp": result}, []any{result.Get("buffer")})
}
