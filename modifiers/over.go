package modifiers

import (
	"image"

	"github.com/gen2brain/webp"
	"github.com/pkg/errors"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal"
)

// Over blends the second emote over the first one, frame by frame, so both
// animations stay in sync.
// TODO: maybe rename to stackz
func Over(first, second *webp.WEBP) (*webp.WEBP, error) {
	firstFrame := internal.RGBA(first.Image[0])
	secondFrame := internal.RGBA(second.Image[0])
	if firstFrame.Rect.Dx() != secondFrame.Rect.Dx() ||
		firstFrame.Rect.Dy() != secondFrame.Rect.Dy() {
		return nil, errors.Errorf(
			"unequal sizes on over: %dx%d and %dx%d",
			firstFrame.Rect.Dx(), firstFrame.Rect.Dy(),
			secondFrame.Rect.Dx(), secondFrame.Rect.Dy(),
		)
	}

	mergedTimestamps := internal.MergeTimeSeries(first.Delay, second.Delay)

	images := make([]image.Image, len(mergedTimestamps))
	delays := make([]int, len(mergedTimestamps))
	for k, ts := range mergedTimestamps {
		firstFrame := internal.RGBA(first.Image[ts.Frames[0]])
		secondFrame := internal.RGBA(second.Image[ts.Frames[1]])
		// buffer must be freshly allocated per frame: frames are stored by
		// reference, so a reused buffer would make all frames the same image
		buf := append([]uint8{}, firstFrame.Pix...)
		for i := 0; i < len(buf); i += 4 {
			// TODO(OPTIMIZE): https://stackoverflow.com/questions/41093527/how-to-blend-two-rgb-unsigned-byte-colors-stored-as-unsigned-32bit-ints-fast
			alpha := int32(secondFrame.Pix[i+3])
			for j := range 3 {
				a := int32(buf[i+j])
				b := int32(secondFrame.Pix[i+j])
				buf[i+j] = uint8((a*(255-alpha) + b*alpha) / 255)
			}
			if uint8(alpha) > buf[i+3] {
				buf[i+3] = uint8(alpha)
			}
		}
		images[k] = &image.RGBA{
			Pix:    buf,
			Stride: firstFrame.Stride,
			Rect:   firstFrame.Rect,
		}
		delays[k] = ts.Delay
	}

	return &webp.WEBP{
		Image:     images,
		Delay:     delays,
		LoopCount: first.LoopCount * second.LoopCount,
	}, nil
}
