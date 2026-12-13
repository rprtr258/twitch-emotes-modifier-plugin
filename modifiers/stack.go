package modifiers

import (
	"image"

	"github.com/gen2brain/webp"
	"github.com/pkg/errors"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal"
)

func concatX(a, b *image.RGBA) *image.RGBA {
	buf := make([]uint8, 0, len(a.Pix)+len(b.Pix))
	for i := 0; i < a.Rect.Dy(); i++ {
		buf = append(buf, a.Pix[i*a.Stride:][:a.Stride]...)
		buf = append(buf, b.Pix[i*b.Stride:][:b.Stride]...)
	}

	return &image.RGBA{
		Pix:    buf,
		Stride: a.Stride + b.Stride,
		Rect:   image.Rect(0, 0, a.Rect.Dx()+b.Rect.Dx(), a.Rect.Dy()),
	}
}

// StackX places two emotes side by side, merging their animations frame by
// frame so both stay in sync.
// TODO: fix animation slowdown for some reason for >dup>revt>stackx and >dup>revt>stacky
func StackX(first, second *webp.WEBP) (*webp.WEBP, error) {
	firstFrame := internal.RGBA(first.Image[0])
	secondFrame := internal.RGBA(second.Image[0])
	if firstFrame.Rect.Dy() != secondFrame.Rect.Dy() {
		return nil, errors.Errorf(
			"unequal heights on x-stack: %d and %d",
			firstFrame.Rect.Dy(), secondFrame.Rect.Dy(),
		)
	}

	mergedTimestamps := internal.MergeTimeSeries(first.Delay, second.Delay)

	images := make([]image.Image, len(mergedTimestamps))
	delays := make([]int, len(mergedTimestamps))
	// TODO: cache same frames stacked
	for i, ts := range mergedTimestamps {
		images[i] = concatX(
			internal.RGBA(first.Image[ts.Frames[0]]),
			internal.RGBA(second.Image[ts.Frames[1]]),
		)
		delays[i] = ts.Delay
	}

	return &webp.WEBP{
		Image:     images,
		Delay:     delays,
		LoopCount: first.LoopCount * second.LoopCount,
	}, nil
}

func concatY(a, b *image.RGBA) *image.RGBA {
	buf := make([]uint8, 0, len(a.Pix)+len(b.Pix))
	buf = append(buf, a.Pix...)
	buf = append(buf, b.Pix...)

	return &image.RGBA{
		Pix:    buf,
		Stride: a.Stride,
		Rect:   image.Rect(0, 0, a.Rect.Dx(), a.Rect.Dy()+b.Rect.Dy()),
	}
}

// StackY places two emotes one above the other, merging their animations
// frame by frame so both stay in sync.
func StackY(first, second *webp.WEBP) (*webp.WEBP, error) {
	firstFrame := internal.RGBA(first.Image[0])
	secondFrame := internal.RGBA(second.Image[0])
	if firstFrame.Rect.Dx() != secondFrame.Rect.Dx() {
		return nil, errors.Errorf(
			"unequal widths on y-stack: %d and %d",
			firstFrame.Rect.Dx(), secondFrame.Rect.Dx(),
		)
	}

	mergedTimestamps := internal.MergeTimeSeries(first.Delay, second.Delay)

	// TODO: cache same frames stacked
	images := make([]image.Image, len(mergedTimestamps))
	delays := make([]int, len(mergedTimestamps))
	for i, ts := range mergedTimestamps {
		images[i] = concatY(
			internal.RGBA(first.Image[ts.Frames[0]]),
			internal.RGBA(second.Image[ts.Frames[1]]),
		)
		delays[i] = ts.Delay
	}

	return &webp.WEBP{
		Image:     images,
		Delay:     delays,
		LoopCount: first.LoopCount * second.LoopCount,
	}, nil
}

// StackT plays the first emote and then the second one, one after another.
func StackT(first, second *webp.WEBP) (*webp.WEBP, error) {
	images := make([]image.Image, 0, len(first.Image)+len(second.Image))
	delays := make([]int, 0, len(first.Delay)+len(second.Delay))

	for i, frame := range first.Image {
		images = append(images, frame)
		delays = append(delays, first.Delay[i])
	}
	for i, frame := range second.Image {
		images = append(images, frame)
		delays = append(delays, second.Delay[i])
	}

	return &webp.WEBP{
		Image:     images,
		Delay:     delays,
		LoopCount: first.LoopCount + second.LoopCount,
	}, nil
}
