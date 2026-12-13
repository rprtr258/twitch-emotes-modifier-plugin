package main

import (
	"fmt"
	"os"

	"github.com/gen2brain/webp"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal"
)

func loadEmote(filename string) (*webp.WEBP, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	anim, err := webp.DecodeAll(f)
	if err != nil {
		return nil, err
	}

	return anim, nil
}

func runDump(filename string) error {
	img, err := loadEmote(filename)
	if err != nil {
		return err
	}

	fmt.Println("Dimensions:", img.Image[0].Bounds().Dx(), "*", img.Image[0].Bounds().Dy())
	fmt.Println("Frames:", len(img.Image))
	fmt.Println("Durations:", img.Delay)
	fmt.Println("Timestamps:", internal.DelaysToTimestamps(img.Delay))
	return nil
}
