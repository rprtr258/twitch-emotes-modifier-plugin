package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
)

func run() error {
	if len(os.Args) < 2 {
		name := filepath.Base(os.Args[0])
		fmt.Printf("usage: %[1]s <query>\n       %[1]s dump <path>\n       %[1]s api\n", name)
		return errors.Errorf("")
	}
	switch os.Args[1] {
	case "dump":
		return runDump(os.Args[2])
	case "api":
		return runApi()
	default:
		return runTwemod(strings.Join(os.Args[1:], " "))
	}
}

func main() {
	if err := run(); err != nil {
		log.Fatal().Err(err).Send()
	}
}
