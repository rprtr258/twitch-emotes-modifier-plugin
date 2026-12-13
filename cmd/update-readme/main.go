// Command update-readme regenerates the "Examples" section of readme.md:
// runs every example query, attaches its result image below it, and exits
// non-zero if any example fails. Run from the repository root.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/internal/logic"
)

const (
	readmePath  = "readme.md"
	examplesDir = "examples"
	startMarker = "<!-- examples:start -->"
	endMarker   = "<!-- examples:end -->"
)

var queryLine = regexp.MustCompile("^`([^`]+)`$")

var errExamplesFailed = errors.New("some examples failed to run")

// runs one query, returns the result id on success
func runQuery(query string) (string, error) {
	id, err := logic.ProcessQuery(
		logic.DefaultUserID,
		logic.ParseTokens(logic.TokenRE.FindAllString(query, -1)),
	)
	if err != nil {
		return "", err
	}

	if _, err := os.Stat(string(id) + ".webp"); err != nil {
		return "", errors.Wrapf(err, "result %s.webp not found", id)
	}

	return string(id), nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}

	return os.WriteFile(dst, data, 0o666)
}

func run() error {
	contentBytes, err := os.ReadFile(readmePath)
	if err != nil {
		return err
	}
	content := string(contentBytes)

	startIdx := strings.Index(content, startMarker)
	endIdx := strings.Index(content, endMarker)
	if startIdx < 0 || endIdx < startIdx+len(startMarker) {
		return errors.Errorf("markers %s..%s not found in %s", startMarker, endMarker, readmePath)
	}

	var queries []string
	for line := range strings.SplitSeq(content[startIdx+len(startMarker):endIdx], "\n") {
		if m := queryLine.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			queries = append(queries, m[1])
		}
	}
	if len(queries) == 0 {
		return errors.Errorf("no example queries between markers in %s", readmePath)
	}

	var (
		section   strings.Builder
		resultIDs []string
		failed    = 0
	)
	for _, query := range queries {
		id, err := runQuery(query)
		if err != nil {
			failed++
			fmt.Fprintf(os.Stderr, "FAIL: %s\n  %v\n", query, err)
			fmt.Fprintf(&section, "\n`%s`\n", query)
			continue
		}

		fmt.Fprintf(&section, "\n`%s`\n\n![%s](%s/%s.webp)\n", query, query, examplesDir, id)
		resultIDs = append(resultIDs, id)
	}

	content = content[:startIdx+len(startMarker)] + section.String() + content[endIdx:]
	if err := os.WriteFile(readmePath, []byte(content), 0o666); err != nil {
		return err
	}

	if err := os.RemoveAll(examplesDir); err != nil {
		return err
	}
	if err := os.MkdirAll(examplesDir, 0o777); err != nil {
		return err
	}
	for _, id := range resultIDs {
		if err := copyFile(id+".webp", filepath.Join(examplesDir, id+".webp")); err != nil {
			return err
		}
	}

	fmt.Printf("%d/%d examples passed\n", len(queries)-failed, len(queries))
	if failed > 0 {
		return errExamplesFailed
	}

	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal().Err(err).Send()
	}
}
