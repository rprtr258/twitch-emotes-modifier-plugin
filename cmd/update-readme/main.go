// Command update-readme regenerates the "Examples" section and the operator
// demo tables of readme.md: runs every example query and operator demo,
// attaches result images, and exits non-zero if any example fails.
// Run from the repository root.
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
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository/seventv"
)

const (
	readmePath  = "readme.md"
	examplesDir = "examples"
	startMarker = "<!-- examples:start -->"
	endMarker   = "<!-- examples:end -->"
)

var queryLine = regexp.MustCompile("^`([^`]+)`$")

var errExamplesFailed = errors.New("some examples failed to run")

// emotes used in operator demos
const (
	emoteTrollDespair = "TrollDespair"
	emoteSnowTime     = "SnowTime"
	emoteDIESOFCRINGE = "DIESOFCRINGE"
	emoteVahui        = "vahui"
	emotePeepoClap    = "peepoClap"
)

// commandExample shows one operator at work: example command and the stack before
// and after it. Non-empty after names the resulting stack (meta operators do
// not produce a new emote); otherwise command is run to get the result image.
type commandExample struct {
	command string
	before  []string
	after   []string
}

var operatorSections = []struct {
	marker string
	demos  []commandExample
}{
	{
		marker: "nilary",
		demos: []commandExample{
			{command: "vahui>dup", before: []string{emoteVahui}, after: []string{emoteVahui, emoteVahui}},
			{command: "vahui,peepoClap>swap", before: []string{emoteVahui, emotePeepoClap}, after: []string{emotePeepoClap, emoteVahui}},
		},
	},
	{
		marker: "unary",
		demos: []commandExample{
			{command: "DIESOFCRINGE>revx", before: []string{emoteDIESOFCRINGE}},
			{command: "DIESOFCRINGE>revy", before: []string{emoteDIESOFCRINGE}},
			{command: "DIESOFCRINGE>revt", before: []string{emoteDIESOFCRINGE}},
			{command: "DIESOFCRINGE>iscalex", before: []string{emoteDIESOFCRINGE}},
			{command: "DIESOFCRINGE>iscaley", before: []string{emoteDIESOFCRINGE}},
			{command: "DIESOFCRINGE>iscalet", before: []string{emoteDIESOFCRINGE}},
			{command: "DIESOFCRINGE>dscalex", before: []string{emoteDIESOFCRINGE}},
			{command: "DIESOFCRINGE>dscaley", before: []string{emoteDIESOFCRINGE}},
			{command: "DIESOFCRINGE>dscalet", before: []string{emoteDIESOFCRINGE}},
		},
	},
	{
		marker: "binary",
		demos: []commandExample{
			{command: "TrollDespair,SnowTime>over", before: []string{emoteTrollDespair, emoteSnowTime}},
			{command: "vahui,DIESOFCRINGE>stackx", before: []string{emoteVahui, emoteDIESOFCRINGE}},
			{command: "vahui,peepoClap>stacky", before: []string{emoteVahui, emotePeepoClap}},
			{command: "vahui,peepoClap>stackt", before: []string{emoteVahui, emotePeepoClap}},
		},
	},
}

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

// replaces readme content between the markers with the given section
func splice(content, sectionStart, sectionEnd, section string) (string, error) {
	startIdx := strings.Index(content, sectionStart)
	endIdx := strings.Index(content, sectionEnd)
	if startIdx < 0 || endIdx < startIdx+len(sectionStart) {
		return "", errors.Errorf("markers %s..%s not found in %s", sectionStart, sectionEnd, readmePath)
	}

	return content[:startIdx+len(sectionStart)] + section + content[endIdx:], nil
}

// runs every example query, returns the section markdown, result ids and the
// number of failed queries
func runExamples(queries []string) (string, []string, int) {
	var (
		section   strings.Builder
		resultIDs []string
		failed    = 0
	)
	for _, query := range queries {
		id, err := runQuery(query)
		if err != nil {
			failed++
			log.Info().Str("query", query).Err(err).Send()
			fmt.Fprintf(&section, "\n`%s`\n", query)
			continue
		}

		fmt.Fprintf(&section, "\n`%s`\n\n![%s](%s/%s.webp)\n", query, query, examplesDir, id)
		resultIDs = append(resultIDs, id)
	}

	return section.String(), resultIDs, failed
}

// renders stack images for emote names, collecting source ids to copy
func stackCell(names []string, imageIDs *[]string) (string, error) {
	var seventvRepo seventv.Repository

	parts := make([]string, 0, len(names))
	for _, name := range names {
		id, err := seventvRepo.GetEmoteID(logic.DefaultUserID, name)
		if err != nil {
			return "", errors.Wrapf(err, "resolve emote %q", name)
		}

		*imageIDs = append(*imageIDs, id)
		parts = append(parts, fmt.Sprintf("![%s](%s/%s.webp)", name, examplesDir, id))
	}

	return strings.Join(parts, " "), nil
}

// builds operator demo tables, returns them by section marker and the ids of
// all images referenced in the tables
func buildOperatorTables() (map[string]string, []string, error) {
	tables := make(map[string]string, len(operatorSections))
	var imageIDs []string
	for _, operatorSection := range operatorSections {
		var table strings.Builder
		// leading newline keeps the table out of the marker's html block
		table.WriteString("\n| command | stack before | stack after |\n|---|---|---|\n")
		for _, demo := range operatorSection.demos {
			beforeCell, err := stackCell(demo.before, &imageIDs)
			if err != nil {
				return nil, nil, err
			}

			var afterCell string
			if len(demo.after) > 0 {
				if afterCell, err = stackCell(demo.after, &imageIDs); err != nil {
					return nil, nil, err
				}
			} else {
				id, err := runQuery(demo.command)
				if err != nil {
					return nil, nil, errors.Wrapf(err, "operator demo %s", demo.command)
				}

				imageIDs = append(imageIDs, id)
				afterCell = fmt.Sprintf("![%s](%s/%s.webp)", demo.command, examplesDir, id)
			}

			fmt.Fprintf(&table, "| `%s` | %s | %s |\n", demo.command, beforeCell, afterCell)
		}

		tables[operatorSection.marker] = table.String()
	}

	return tables, imageIDs, nil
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

	examplesSection, resultIDs, failed := runExamples(queries)
	if content, err = splice(content, startMarker, endMarker, examplesSection); err != nil {
		return err
	}

	tables, demoIDs, err := buildOperatorTables()
	if err != nil {
		return err
	}
	for _, operatorSection := range operatorSections {
		sectionStart := fmt.Sprintf("<!-- operators:%s:start -->", operatorSection.marker)
		sectionEnd := fmt.Sprintf("<!-- operators:%s:end -->", operatorSection.marker)
		if content, err = splice(content, sectionStart, sectionEnd, tables[operatorSection.marker]); err != nil {
			return err
		}
	}

	if err := os.WriteFile(readmePath, []byte(content), 0o666); err != nil {
		return err
	}

	if err := os.RemoveAll(examplesDir); err != nil {
		return err
	}
	if err := os.MkdirAll(examplesDir, 0o777); err != nil {
		return err
	}
	copied := map[string]bool{}
	for _, id := range append(resultIDs, demoIDs...) {
		if copied[id] {
			continue
		}
		copied[id] = true

		if err := copyFile(id+".webp", filepath.Join(examplesDir, id+".webp")); err != nil {
			return err
		}
	}

	log.Info().Int("passed", len(queries)-failed).Int("total", len(queries)).Msg("passed")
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
