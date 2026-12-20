// Command wasm runs a single preview inside a browser worker.
package main

import (
	"encoding/json"
	"os"
	"syscall/js"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal/logic"
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository/seventv"
)

func tree(node *logic.PreviewNode) map[string]any {
	inputs := make([]any, len(node.Inputs))
	for i, child := range node.Inputs {
		inputs[i] = tree(child)
	}
	return map[string]any{"name": node.Name, "image": node.Image, "copyOf": node.CopyOf, "inputs": inputs}
}

// The page owns the persistent cache. Request only the IDs reached by this
// evaluation, leaving unrelated images outside the worker.
func lookup(id string) []byte {
	ready := make(chan js.Value, 1)
	done := js.FuncOf(func(_ js.Value, args []js.Value) any {
		ready <- args[0]
		return nil
	})
	defer done.Release()
	js.Global().Call("lookupImage", id, done)
	data := <-ready
	if data.IsNull() {
		return nil
	}
	buf := make([]byte, data.Length())
	js.CopyBytesToGo(buf, data)
	return buf
}

func main() {
	query := os.Args[1]
	var ids map[string]string
	if err := json.Unmarshal([]byte(os.Args[2]), &ids); err != nil {
		js.Global().Call("postMessage", map[string]any{"error": err.Error()})
		return
	}
	hits := make(map[string]bool)
	preview, err := logic.RenderPreview(seventv.Repository{}, ids, query, func(id string) []byte {
		data := lookup(id)
		hits[id] = len(data) > 0
		return data
	})

	images := make(map[string]any, len(preview.Images))
	buffers := make([]any, 0, len(preview.Images))
	for id, data := range preview.Images {
		if hits[id] {
			continue // The page already has this WebP.
		}
		result := js.Global().Get("Uint8Array").New(len(data))
		js.CopyBytesToJS(result, data)
		images[id] = result
		buffers = append(buffers, result.Get("buffer"))
	}
	message := map[string]any{"images": images}
	if err != nil {
		message["error"] = err.Error()
	} else {
		message["tree"] = tree(preview.Root)
	}
	js.Global().Call("postMessage", message, buffers)
}
