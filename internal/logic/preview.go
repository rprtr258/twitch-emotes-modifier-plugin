package logic

import (
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository"
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository/seventv"
)

// Preview keeps one encoded WebP per distinct source or intermediate result.
type Preview struct {
	Root   *PreviewNode
	Images map[string][]byte
}

type PreviewNode struct {
	Name   string
	Image  string
	CopyOf string
	Inputs []*PreviewNode
}

type previewTrace struct {
	words []string
	nodes []*PreviewNode
}

// RenderPreview returns completed images even if a later step fails, so a
// corrected expression can reuse them. Root is only set on success.
func RenderPreview(repo seventv.Repository, ids map[string]string, query string, lookup func(string) []byte) (*Preview, error) {
	store := repository.EmotesRepository{Memory: make(map[string][]byte), Lookup: lookup}
	preview := &Preview{Images: store.Memory}
	var trace previewTrace
	_, err := renderChat(repo, ids, query, store, &trace)
	if err == nil {
		preview.Root = trace.nodes[0]
	}
	return preview, err
}

// Mirror the evaluator's stack after each successful step. The new depth
// determines which nodes were consumed, including on an image cache hit.
func (t *previewTrace) record(i int, tok token, elems []token) {
	top := len(elems) - 1
	id, _ := elems[top].(intermediateEmoteToken)
	node := &PreviewNode{Name: t.words[i], Image: string(id)}
	switch tok {
	case modifierToken("dup"):
		// A reference keeps repeated duplication linear in the query size.
		node.CopyOf = t.nodes[top-1].Name
	case modifierToken("swap"):
		a, b := t.nodes[top-1], t.nodes[top]
		t.nodes[top-1] = &PreviewNode{Name: "swap", Image: b.Image, Inputs: []*PreviewNode{b}}
		node.Inputs = []*PreviewNode{a}
	default:
		node.Inputs = append(node.Inputs, t.nodes[top:]...)
	}
	t.nodes = append(t.nodes[:top], node)
}
