package main

import (
	"fmt"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal/logic"
)

func runTwemod(query string) error {
	id, err := logic.ProcessQuery(logic.DefaultUserID, logic.ParseQuery(query))
	if err != nil {
		return err
	}

	fmt.Println(id)
	return nil
}
