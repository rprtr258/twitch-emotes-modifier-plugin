package repository

import (
	"bytes"
	"image"
	"os"
	"testing"

	"github.com/gen2brain/webp"
	"github.com/stretchr/testify/require"
)

func testAnim(t *testing.T) *webp.WEBP {
	t.Helper()

	frame := image.NewRGBA(image.Rect(0, 0, 2, 1))
	frame.Pix[0], frame.Pix[3] = 255, 255

	frame2 := image.NewRGBA(image.Rect(0, 0, 2, 1))
	frame2.Pix[1], frame2.Pix[3] = 255, 255

	return &webp.WEBP{
		Image:     []image.Image{frame, frame2},
		Delay:     []int{100, 200},
		LoopCount: 0,
	}
}

func chdirTemp(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
}

func TestObjectStoreRoundtrip(t *testing.T) {
	chdirTemp(t)

	var repo EmotesRepository
	anim := testAnim(t)
	require.NoError(t, repo.SaveObject(anim, "obj01"))
	require.True(t, repo.IsCached("obj01"))
	require.False(t, repo.IsCached("obj02"))

	loaded, err := repo.LoadObject("obj01")
	require.NoError(t, err)
	require.Equal(t, anim.Image[0].Bounds(), loaded.Image[0].Bounds())
	require.Equal(t, anim.Delay, loaded.Delay)
}

func TestLoadObjectMissing(t *testing.T) {
	chdirTemp(t)

	var repo EmotesRepository
	_, err := repo.LoadObject("obj02")
	require.ErrorContains(t, err, "failed loading object")
}

func TestLoadFile(t *testing.T) {
	chdirTemp(t)

	anim := testAnim(t)
	var buf bytes.Buffer
	require.NoError(t, webp.EncodeAll(&buf, anim))
	require.NoError(t, os.WriteFile("custom-name.webp", buf.Bytes(), 0o666))

	loaded, err := LoadFile("custom-name.webp")
	require.NoError(t, err)
	require.Equal(t, anim.Image[0].Bounds(), loaded.Image[0].Bounds())

	_, err = LoadFile("missing.webp")
	require.Error(t, err)
}
