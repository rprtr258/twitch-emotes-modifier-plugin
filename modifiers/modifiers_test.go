package modifiers

import (
	"image"
	"image/color"
	"testing"

	"github.com/gen2brain/webp"
	"github.com/stretchr/testify/require"
)

func solid(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i+0] = c.R
		img.Pix[i+1] = c.G
		img.Pix[i+2] = c.B
		img.Pix[i+3] = c.A
	}
	return img
}

func testAnim(delays []int, frames ...*image.RGBA) *webp.WEBP {
	images := make([]image.Image, len(frames))
	for i, frame := range frames {
		images[i] = frame
	}
	return &webp.WEBP{Image: images, Delay: delays, LoopCount: 3}
}

func pixel(t *testing.T, img image.Image, x, y int) color.RGBA {
	t.Helper()
	r, g, b, a := img.At(x, y).RGBA()
	return color.RGBA{
		R: uint8(r >> 8),
		G: uint8(g >> 8),
		B: uint8(b >> 8),
		A: uint8(a >> 8),
	}
}

var (
	red    = color.RGBA{R: 255, A: 255}
	green  = color.RGBA{G: 255, A: 255}
	blue   = color.RGBA{B: 255, A: 255}
	cyan   = color.RGBA{G: 255, B: 255, A: 255}
	cutout = color.RGBA{R: 10, G: 20, B: 30}
)

func TestReverseX(t *testing.T) {
	in := testAnim([]int{100}, solid(2, 1, red))
	in.Image[0].(*image.RGBA).Set(1, 0, blue)
	out, err := ReverseX(in)
	require.NoError(t, err)
	require.Equal(t, blue, pixel(t, out.Image[0], 0, 0))
	require.Equal(t, red, pixel(t, out.Image[0], 1, 0))
	// time axis must be untouched
	require.Equal(t, in.Delay, out.Delay)
	require.Equal(t, in.LoopCount, out.LoopCount)
}

func TestReverseY(t *testing.T) {
	in := testAnim([]int{100},
		solid(1, 2, red), // top red, bottom black
	)
	in.Image[0].(*image.RGBA).Set(0, 1, blue)
	out, err := ReverseY(in)
	require.NoError(t, err)
	require.Equal(t, blue, pixel(t, out.Image[0], 0, 0))
	require.Equal(t, red, pixel(t, out.Image[0], 0, 1))
}

func TestReverseT(t *testing.T) {
	in := testAnim([]int{100, 200, 300},
		solid(1, 1, red), solid(1, 1, green), solid(1, 1, blue),
	)
	out, err := ReverseT(in)
	require.NoError(t, err)
	require.Equal(t, blue, pixel(t, out.Image[0], 0, 0))
	require.Equal(t, green, pixel(t, out.Image[1], 0, 0))
	require.Equal(t, red, pixel(t, out.Image[2], 0, 0))
	require.Equal(t, []int{300, 200, 100}, out.Delay)
	require.Equal(t, in.LoopCount, out.LoopCount)
}

func TestScaleX(t *testing.T) {
	in := testAnim([]int{100}, solid(2, 1, red))
	in.Image[0].(*image.RGBA).Set(1, 0, blue)
	out, err := ScaleX(in, 2)
	require.NoError(t, err)
	require.Equal(t, 4, out.Image[0].Bounds().Dx())
	require.Equal(t, 1, out.Image[0].Bounds().Dy())
	// nearest neighbor sampling: out[i] = in[i/scale]
	require.Equal(t, red, pixel(t, out.Image[0], 0, 0))
	require.Equal(t, red, pixel(t, out.Image[0], 1, 0))
	require.Equal(t, blue, pixel(t, out.Image[0], 2, 0))
	require.Equal(t, blue, pixel(t, out.Image[0], 3, 0))
}

func TestScaleXDown(t *testing.T) {
	in := testAnim([]int{100}, solid(4, 1, red))
	in.Image[0].(*image.RGBA).Set(1, 0, green)
	in.Image[0].(*image.RGBA).Set(2, 0, blue)
	in.Image[0].(*image.RGBA).Set(3, 0, cyan)
	out, err := ScaleX(in, 0.5)
	require.NoError(t, err)
	require.Equal(t, 2, out.Image[0].Bounds().Dx())
	require.Equal(t, red, pixel(t, out.Image[0], 0, 0))
	require.Equal(t, blue, pixel(t, out.Image[0], 1, 0))
}

func TestScaleY(t *testing.T) {
	in := testAnim([]int{100}, solid(1, 2, red))
	in.Image[0].(*image.RGBA).Set(0, 1, blue)
	out, err := ScaleY(in, 2)
	require.NoError(t, err)
	require.Equal(t, 1, out.Image[0].Bounds().Dx())
	require.Equal(t, 4, out.Image[0].Bounds().Dy())
	require.Equal(t, red, pixel(t, out.Image[0], 0, 0))
	require.Equal(t, red, pixel(t, out.Image[0], 0, 1))
	require.Equal(t, blue, pixel(t, out.Image[0], 0, 2))
	require.Equal(t, blue, pixel(t, out.Image[0], 0, 3))
}

func TestScaleT(t *testing.T) {
	in := testAnim([]int{100, 200}, solid(1, 1, red), solid(1, 1, blue))
	out, err := ScaleT(in, 2)
	require.NoError(t, err)
	require.Equal(t, []int{200, 400}, out.Delay)
	// frames must be untouched
	require.Equal(t, in.Image, out.Image)
}

func TestGray(t *testing.T) {
	in := testAnim([]int{100}, solid(2, 1, red))
	in.Image[0].(*image.RGBA).Set(1, 0, cutout) // alpha 0
	out, err := Gray(in)
	require.NoError(t, err)
	require.Equal(t, color.RGBA{R: 76, G: 76, B: 76, A: 255}, pixel(t, out.Image[0], 0, 0)) // 0.299*255 gray round-tripped to RGBA
	// fully transparent pixels keep their color untouched
	require.Equal(t, cutout, pixel(t, out.Image[0], 1, 0))
}

func TestOver(t *testing.T) {
	// half-transparent blue over opaque red: red*(127/255) + blue*(128/255)
	first := solid(1, 1, red)
	second := solid(1, 1, color.RGBA{B: 255, A: 128})
	out, err := Over(testAnim([]int{100}, first), testAnim([]int{100}, second))
	require.NoError(t, err)
	p := pixel(t, out.Image[0], 0, 0)
	require.Equal(t, uint8(127), p.R) // 255*(255-128)/255
	require.Equal(t, uint8(0), p.G)
	require.Equal(t, uint8(128), p.B) // 0*127/255 + 255*128/255
	require.Equal(t, uint8(255), p.A) // max(255, 128)
	// merged time series of two equal single-frame delays
	require.Equal(t, []int{100}, out.Delay)
}

func TestOverSizeMismatch(t *testing.T) {
	_, err := Over(
		testAnim([]int{100}, solid(1, 1, red)),
		testAnim([]int{100}, solid(2, 1, blue)),
	)
	require.ErrorContains(t, err, "unequal sizes on over")
}

func TestStackX(t *testing.T) {
	out, err := StackX(
		testAnim([]int{100}, solid(1, 1, red)),
		testAnim([]int{100}, solid(1, 1, blue)),
	)
	require.NoError(t, err)
	require.Equal(t, 2, out.Image[0].Bounds().Dx())
	require.Equal(t, 1, out.Image[0].Bounds().Dy())
	require.Equal(t, red, pixel(t, out.Image[0], 0, 0))
	require.Equal(t, blue, pixel(t, out.Image[0], 1, 0))
	require.Equal(t, []int{100}, out.Delay)
	require.Equal(t, 9, out.LoopCount) // 3*3
}

func TestStackXHeightMismatch(t *testing.T) {
	_, err := StackX(
		testAnim([]int{100}, solid(1, 1, red)),
		testAnim([]int{100}, solid(1, 2, blue)),
	)
	require.ErrorContains(t, err, "unequal heights")
}

func TestStackY(t *testing.T) {
	out, err := StackY(
		testAnim([]int{100}, solid(1, 1, red)),
		testAnim([]int{100}, solid(1, 1, blue)),
	)
	require.NoError(t, err)
	require.Equal(t, 1, out.Image[0].Bounds().Dx())
	require.Equal(t, 2, out.Image[0].Bounds().Dy())
	require.Equal(t, red, pixel(t, out.Image[0], 0, 0))
	require.Equal(t, blue, pixel(t, out.Image[0], 0, 1))
}

func TestStackYWidthMismatch(t *testing.T) {
	_, err := StackY(
		testAnim([]int{100}, solid(1, 1, red)),
		testAnim([]int{100}, solid(2, 1, blue)),
	)
	require.ErrorContains(t, err, "unequal widths")
}

func TestStackT(t *testing.T) {
	out, err := StackT(
		testAnim([]int{100}, solid(1, 1, red)),
		testAnim([]int{200, 300}, solid(1, 1, blue), solid(1, 1, green)),
	)
	require.NoError(t, err)
	require.Len(t, out.Image, 3)
	require.Equal(t, red, pixel(t, out.Image[0], 0, 0))
	require.Equal(t, blue, pixel(t, out.Image[1], 0, 0))
	require.Equal(t, green, pixel(t, out.Image[2], 0, 0))
	require.Equal(t, []int{100, 200, 300}, out.Delay)
	require.Equal(t, 6, out.LoopCount) // 3+3
}

func TestSlideIn(t *testing.T) {
	// delays [100,100,100,100]: timestamps [100,200,300,400], d=.25,.5,.75,1,
	// dx = -int(width*(1-d)^2) = -2, -1, 0, 0 for width=4
	in := testAnim([]int{100, 100, 100, 100},
		solid(4, 1, red), solid(4, 1, red), solid(4, 1, red), solid(4, 1, red),
	)
	out, err := SlideIn(in)
	require.NoError(t, err)
	// first frame is shifted left by 2: out[0] = in[2]
	require.Equal(t, pixel(t, in.Image[0], 2, 0), pixel(t, out.Image[0], 0, 0))
	// last frame is in place: out[3] = in[3]
	require.Equal(t, pixel(t, in.Image[3], 0, 0), pixel(t, out.Image[3], 0, 0))
}

func TestShake(t *testing.T) {
	in := testAnim([]int{100, 100}, solid(4, 4, red))
	out, err := Shake(in)
	require.NoError(t, err)
	// frames keep their dimensions, only the content is shifted
	for i := range out.Image {
		require.Equal(t, image.Rect(0, 0, 4, 4), out.Image[i].Bounds())
	}
}

func TestRave(t *testing.T) {
	in := testAnim([]int{100, 100}, solid(1, 1, red), solid(1, 1, red))
	out, err := Rave(in)
	require.NoError(t, err)
	// the hue of each frame is taken at its cumulative end timestamp:
	// frame 0 of two 100ms frames gets hue 180, frame 1 gets hue 360=0
	require.Equal(t, cyan, pixel(t, out.Image[0], 0, 0))
	require.Equal(t, red, pixel(t, out.Image[1], 0, 0))
}
