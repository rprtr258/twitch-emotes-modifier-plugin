// Package modifiers implements pure transformations of animated webp emotes:
// each function maps an input animation to an output animation without
// touching storage, the network, or the query language.
package modifiers

import (
	"image"
	"image/color"
)

type shiftedImage struct {
	img image.Image
	dx  int
	dy  int
}

func (im shiftedImage) ColorModel() color.Model {
	return im.img.ColorModel()
}

func (im shiftedImage) Bounds() image.Rectangle {
	return im.img.Bounds()
}

func (im shiftedImage) At(x, y int) color.Color {
	return im.img.At(x-im.dx, y-im.dy)
}
