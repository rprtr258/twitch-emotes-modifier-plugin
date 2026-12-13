package main

import (
	"fmt"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal/anim"
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository"
)

func runDump(filename string) error {
	img, err := repository.LoadFile(filename)
	if err != nil {
		return err
	}

	fmt.Println("Dimensions:", img.Image[0].Bounds().Dx(), "*", img.Image[0].Bounds().Dy())
	fmt.Println("Frames:", len(img.Image))
	fmt.Println("Durations:", img.Delay)
	fmt.Println("Timestamps:", anim.DelaysToTimestamps(img.Delay))
	return nil
}
