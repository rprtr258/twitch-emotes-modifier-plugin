package modifiers

import (
	"image"
	"math/rand"

	"github.com/gen2brain/webp"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal/anim"
)

// Shake offsets every frame by a random shift within half the frame size.
func Shake(in *webp.WEBP) (*webp.WEBP, error) {
	first := anim.RGBA(in.Image[0])
	width := first.Rect.Dx()
	height := first.Rect.Dy()

	images := make([]image.Image, len(in.Image))
	for i, frame := range in.Image {
		images[i] = shiftedImage{
			img: frame,
			dx:  rand.Intn(width) - width/2,
			dy:  rand.Intn(height) - height/2,
		}
	}

	return &webp.WEBP{
		Image:     images,
		Delay:     in.Delay,
		LoopCount: in.LoopCount,
	}, nil
}
