package logic

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/gen2brain/webp"
	"github.com/stretchr/testify/require"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository"
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository/seventv"
)

func TestChatStackXExample(t *testing.T) {
	// Use the checked-in source animations so changes to the channel do not affect the test.
	a, err := repository.LoadFile("../../examples/01G7A85KAR00029YRR37CZ12TD.webp")
	require.NoError(t, err)
	b, err := repository.LoadFile("../../examples/01FCX95ZG80009QXBMY7YYTVBJ.webp")
	require.NoError(t, err)
	require.NoError(t, checkChatSize("stackx", nil, []*webp.WEBP{a, b}))
}

func TestChatFrameLimits(t *testing.T) {
	animation := func(width, frames, delay int) *webp.WEBP {
		img := &webp.WEBP{Image: make([]image.Image, frames), Delay: make([]int, frames)}
		img.Image[0] = image.NewRGBA(image.Rect(0, 0, width, 128))
		for i := range img.Delay {
			img.Delay[i] = delay
		}
		return img
	}
	a := animation(128, 700, 100)
	// Both animations change at the same time, producing 700 frames, not 1400.
	require.NoError(t, checkChatSize("stackx", nil, []*webp.WEBP{a, a}))
	require.ErrorContains(t, checkChatSize("stackt", nil, []*webp.WEBP{a, a}), "1400 frames")
	require.ErrorContains(t, checkChatSize("stackx", nil, []*webp.WEBP{a, animation(512, 700, 100)}), "pixel limit")
	require.ErrorContains(t, checkChatSize("over", nil, []*webp.WEBP{a, animation(128, 2, 1)}), "exceeds 1200 frames")
}

func TestChatCacheUsesResolvedEmoteIDs(t *testing.T) {
	chdirTemp(t)
	writeAnim(t, "first", []int{100}, color.RGBA{R: 255, A: 255})
	writeAnim(t, "second", []int{100}, color.RGBA{B: 255, A: 255})

	render := func(name, id string) string {
		t.Helper()
		result, err := RenderChat(seventv.Repository{}, map[string]string{name: id}, name+" dup revx stackx")
		require.NoError(t, err)
		return result
	}
	first := render("Cat", "first")
	require.NotEqual(t, first, render("Cat", "second"))
	require.Equal(t, first, render("Alias", "first"))
	require.Equal(t, first, render("1984", "first"))
	require.Equal(t, first, render(strings.Repeat("з", 130), "first"))
}
