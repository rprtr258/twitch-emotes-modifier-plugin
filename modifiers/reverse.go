package modifiers

import (
	"image"

	"github.com/gen2brain/webp"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal"
)

// TODO: maybe rename to mirror{x,y,t}

// ReverseX mirrors every frame along the x axis.
func ReverseX(in *webp.WEBP) (*webp.WEBP, error) {
	images := make([]image.Image, len(in.Image))
	for k, frame := range internal.ToRGBAs(in.Image) {
		buf := append([]uint8{}, frame.Pix...)
		for row := range frame.Rect.Dy() {
			stride := row * frame.Stride
			for i, j := 0, frame.Stride-4; i < j; i, j = i+4, j-4 {
				buf[stride+i+0], buf[stride+j+0] = buf[stride+j+0], buf[stride+i+0]
				buf[stride+i+1], buf[stride+j+1] = buf[stride+j+1], buf[stride+i+1]
				buf[stride+i+2], buf[stride+j+2] = buf[stride+j+2], buf[stride+i+2]
				buf[stride+i+3], buf[stride+j+3] = buf[stride+j+3], buf[stride+i+3]
			}
		}

		images[k] = &image.RGBA{
			Pix:    buf,
			Stride: frame.Stride,
			Rect:   frame.Rect,
		}
	}

	return &webp.WEBP{
		Image:     images,
		Delay:     in.Delay,
		LoopCount: in.LoopCount,
	}, nil
}

// ReverseY mirrors every frame along the y axis.
func ReverseY(in *webp.WEBP) (*webp.WEBP, error) {
	images := make([]image.Image, len(in.Image))
	for k, frame := range internal.ToRGBAs(in.Image) {
		buf := append([]uint8{}, frame.Pix...)
		for i, j := 0, frame.Rect.Dy()-1; i < j; i, j = i+1, j-1 {
			strideI := i * frame.Stride
			strideJ := j * frame.Stride
			for k := range frame.Stride {
				buf[strideI+k], buf[strideJ+k] = buf[strideJ+k], buf[strideI+k]
			}
		}

		images[k] = &image.RGBA{
			Pix:    buf,
			Stride: frame.Stride,
			Rect:   frame.Rect,
		}
	}

	return &webp.WEBP{
		Image:     images,
		Delay:     in.Delay,
		LoopCount: in.LoopCount,
	}, nil
}

// ReverseT plays the animation backwards.
func ReverseT(in *webp.WEBP) (*webp.WEBP, error) {
	images := make([]image.Image, len(in.Image))
	delays := make([]int, len(in.Delay))
	for i := range in.Image {
		k := len(in.Image) - i - 1
		images[i] = in.Image[k]
		delays[i] = in.Delay[k]
	}

	return &webp.WEBP{
		Image:     images,
		Delay:     delays,
		LoopCount: in.LoopCount,
	}, nil
}
