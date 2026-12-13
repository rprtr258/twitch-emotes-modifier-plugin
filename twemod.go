package main

import (
	"fmt"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal/logic"
)

const userID = "01FGH31ADR00047CPSV86K53E0"

func runTwemod(query string) error {
	id, err := logic.ProcessQuery(userID, logic.ParseTokens(logic.TokenRE.FindAllString(query, -1)))
	if err != nil {
		return err
	}

	fmt.Println(id)
	return nil
}
