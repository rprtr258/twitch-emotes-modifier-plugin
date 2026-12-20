package logic

import (
	"strings"
	"unicode/utf8"

	"github.com/gen2brain/webp"
	"github.com/pkg/errors"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal/anim"
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository"
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository/seventv"
)

// RenderChat resolves channel aliases before evaluation so the cache keys
// include the underlying emote IDs, even when two rooms use the same name.
func RenderChat(repo seventv.Repository, ids map[string]string, query string) (string, error) {
	return renderChat(repo, ids, query, repository.EmotesRepository{}, nil)
}

func renderChat(repo seventv.Repository, ids map[string]string, query string, store repository.EmotesRepository, trace *previewTrace) (string, error) {
	if utf8.RuneCountInString(query) > 256 {
		return "", errors.New("combination exceeds 256 characters")
	}
	raw := strings.Fields(query)
	if len(raw) > 40 {
		return "", errors.New("combination exceeds 40 tokens")
	}

	tokens := ParseTokens(raw)
	if trace != nil {
		if len(raw) == 0 {
			return "", errors.New("enter an emote or combination")
		}
		trace.words = raw
		// A bare channel alias may itself be a modifier name or number.
		if len(raw) == 1 {
			tokens[0] = seventvEmoteToken(raw[0])
		}
	}
	hasModifier := false
	for i, tok := range tokens {
		if _, ok := tok.(modifierToken); ok {
			hasModifier = true
			continue
		}
		// Channel aliases can be numeric (for example, 1984).
		if id, ok := ids[raw[i]]; ok {
			tokens[i] = intermediateEmoteToken(id)
			continue
		}
		if v, ok := tok.(floatToken); ok {
			if v < 0.125 || v > 4 {
				return "", errors.Errorf("scale %g is outside the allowed range of 0.125 to 4", v)
			}
			continue
		}
		return "", errors.Errorf("unknown channel emote: %s", raw[i])
	}
	if !hasModifier {
		if trace == nil {
			return "", errors.New("missing modifier (try revx)")
		}
		if len(tokens) > 1 {
			return "", errors.New("use a modifier such as stackx to combine multiple emotes")
		}
	}

	for _, tok := range tokens {
		id, ok := tok.(intermediateEmoteToken)
		if !ok || store.IsCached(string(id)) {
			continue
		}
		data, err := repo.Download7tvEmote(string(id))
		if err != nil {
			return "", err
		}
		if err := store.SaveRaw(data, string(id)); err != nil {
			return "", err
		}
	}

	return processQuery("", tokens, stack{chat: true, store: store, trace: trace})
}

// Bound allocations before each transform, including the repeated frames
// produced when a short animation loops for the duration of a longer one.
func checkChatSize(name modifierToken, args []token, imgs []*webp.WEBP) error {
	const (
		maxFrames = 1200
		maxPixels = 32 * 1024 * 1024 // 128 MiB of RGBA output across all frames.
	)
	bounds := imgs[0].Image[0].Bounds()
	width, height, frames := bounds.Dx(), bounds.Dy(), len(imgs[0].Image)
	switch name {
	case "iscalex":
		width *= 2
	case "iscaley":
		height *= 2
	case "dscalex":
		width /= 2
	case "dscaley":
		height /= 2
	case "scalex":
		width = int(float64(width) * float64(args[1].(floatToken)))
	case "scaley":
		height = int(float64(height) * float64(args[1].(floatToken)))
	case "stackt", "stackx", "stacky", "over":
		second := imgs[1].Image[0].Bounds()
		switch name {
		case "stackx":
			width += second.Dx()
		case "stacky":
			height += second.Dy()
		case "stackt":
			if bounds.Size() != second.Size() {
				return errors.Errorf("frame sizes must match, got %dx%d and %dx%d", width, height, second.Dx(), second.Dy())
			}
		}
		frames += len(imgs[1].Image)
		if name != "stackt" {
			a, b := imgs[0], imgs[1]
			ta, tb := duration(a), duration(b)
			if ta < tb {
				ta, tb, a, b = tb, ta, b, a
			}
			if tb == 0 && len(b.Image) > 1 {
				return errors.New("animation has no duration")
			}
			// Reject extreme loop counts before building a timeline. Count
			// coincident transitions and partial loops exactly for the rest.
			if tb > 0 && ta/tb > maxFrames/len(b.Image) {
				return errors.Errorf("looping the shorter animation exceeds %d frames", maxFrames)
			}
			frames = len(anim.MergeTimeSeries(a.Delay, b.Delay))
		}
	}
	if width < 1 || height < 1 || width > 2048 || height > 2048 {
		return errors.Errorf("output is %dx%d, each dimension must be between 1 and 2048 pixels", width, height)
	}
	if frames > maxFrames {
		return errors.Errorf("output has %d frames, limit is %d", frames, maxFrames)
	}
	if width*height*frames > maxPixels {
		return errors.Errorf("output is %dx%d across %d frames, exceeding the %d pixel limit", width, height, frames, maxPixels)
	}
	if name == "rave" && duration(imgs[0]) == 0 {
		return errors.New("rave requires an animation")
	}
	return nil
}

func duration(img *webp.WEBP) int {
	total := 0
	for _, d := range img.Delay {
		total += d
	}
	return total
}
