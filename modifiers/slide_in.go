package modifiers

import (
	"image"

	"github.com/gen2brain/webp"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal"
)

// SlideIn slides the emote in from the left edge, with quadratic easing.
func SlideIn(in *webp.WEBP) (*webp.WEBP, error) {
	timestamps := internal.DelaysToTimestamps(in.Delay)
	totalTime := float64(timestamps[len(timestamps)-1])

	width := internal.RGBA(in.Image[0]).Rect.Dx()
	images := make([]image.Image, len(in.Image))
	for i, frame := range in.Image {
		d := float64(timestamps[i]) / totalTime
		images[i] = shiftedImage{
			img: frame,
			dx:  -int(float64(width) * (1 - d) * (1 - d)),
			dy:  0,
		}
	}

	return &webp.WEBP{
		Image:     images,
		Delay:     in.Delay,
		LoopCount: in.LoopCount,
	}, nil
}
