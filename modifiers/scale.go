package modifiers

import (
	"image"

	"github.com/gen2brain/webp"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal"
)

// ScaleX scales every frame along the x axis by the given factor.
func ScaleX(in *webp.WEBP, scale float64) (*webp.WEBP, error) {
	first := internal.RGBA(in.Image[0])
	newWidth := int(float64(first.Rect.Dx()) * scale)
	stride := newWidth * 4
	height := first.Rect.Dy()

	images := make([]image.Image, len(in.Image))
	for k, frame := range internal.ToRGBAs(in.Image) {
		buf := make([]uint8, stride*height)
		for j := range height {
			for i := range newWidth {
				for k := range 4 {
					buf[j*stride+i*4+k] = frame.Pix[j*frame.Stride+int(float64(i)/scale)*4+k]
				}
			}
		}

		images[k] = &image.RGBA{
			Pix:    buf,
			Stride: stride,
			Rect:   image.Rect(0, 0, newWidth, height),
		}
	}

	return &webp.WEBP{
		Image:     images,
		Delay:     in.Delay,
		LoopCount: in.LoopCount,
	}, nil
}

// ScaleY scales every frame along the y axis by the given factor.
func ScaleY(in *webp.WEBP, scale float64) (*webp.WEBP, error) {
	first := internal.RGBA(in.Image[0])
	newHeight := int(float64(first.Rect.Dy()) * scale)
	width := first.Rect.Dx()

	images := make([]image.Image, len(in.Image))
	for i, frame := range internal.ToRGBAs(in.Image) {
		buf := make([]uint8, frame.Stride*newHeight)
		for j := range newHeight {
			for i := range width {
				for k := range 4 {
					buf[j*frame.Stride+i*4+k] = frame.Pix[int(float64(j)/scale)*frame.Stride+i*4+k]
				}
			}
		}

		images[i] = &image.RGBA{
			Pix:    buf,
			Stride: frame.Stride,
			Rect:   image.Rect(0, 0, width, newHeight),
		}
	}

	return &webp.WEBP{
		Image:     images,
		Delay:     in.Delay,
		LoopCount: in.LoopCount,
	}, nil
}

// ScaleT stretches the frame delays along the time axis by the given factor.
func ScaleT(in *webp.WEBP, scale float64) (*webp.WEBP, error) {
	delays := make([]int, len(in.Delay))
	for i, d := range in.Delay {
		delays[i] = int(float64(d) * scale)
	}

	return &webp.WEBP{
		Image:     in.Image,
		Delay:     delays,
		LoopCount: in.LoopCount,
	}, nil
}
