// Package logic implements the stack language over 7tv emotes: the token
// grammar, the parser, and the evaluator with its content-addressed cache.
package logic

import (
	"strconv"
	"strings"

	"github.com/hedhyw/rex/pkg/rex"
)

var (
	modifierPattern = rex.Group.Composite(
		// ids separator
		rex.Common.Text(`,`),
		// match modifiers
		rex.Common.Text(`>over`),
		rex.Common.Text(`>revx`),
		rex.Common.Text(`>revy`),
		rex.Common.Text(`>revt`),
		rex.Common.Text(`>stackx`),
		rex.Common.Text(`>stacky`),
		rex.Common.Text(`>stackt`),
		rex.Common.Text(`>scalex`),
		rex.Common.Text(`>scaley`),
		rex.Common.Text(`>scalet`),
		rex.Common.Text(`>iscalex`),
		rex.Common.Text(`>iscaley`),
		rex.Common.Text(`>iscalet`),
		rex.Common.Text(`>dscalex`),
		rex.Common.Text(`>dscaley`),
		rex.Common.Text(`>dscalet`),
		rex.Common.Text(`>dup`),
		rex.Common.Text(`>swap`),
		rex.Common.Text(`>gray`),
		rex.Common.Text(`>shake`),
		rex.Common.Text(`>slide_in`),
		rex.Common.Text(`>rave`),
	)
	modifierRE = rex.New(modifierPattern).MustCompile()
	// match emote name
	emoteRE = rex.Common.Class(
		rex.Chars.Alphanumeric(),
		rex.Chars.Runes("-_():"),
	).Repeat().Between(2, 99)
	floatRE = rex.Common.Raw(`[0-9]+\.?[0-9]*`)
	// TokenRE matches every token of the stack language: emote names, float
	// coefficients, and modifiers.
	TokenRE = rex.New(rex.Group.Composite(
		emoteRE,
		floatRE,
		modifierPattern,
	)).MustCompile()
)

type token interface {
	isToken()
}

type seventvEmoteToken string

func (seventvEmoteToken) isToken() {}

type intermediateEmoteToken string

func (intermediateEmoteToken) isToken() {}

type modifierToken string

func (modifierToken) isToken() {}

type floatToken float64

func (floatToken) isToken() {}

// ParseTokens classifies raw token strings into typed stack-machine tokens:
// modifiers first, then floats, everything else is a 7tv emote name.
func ParseTokens(tokens []string) []token {
	res := make([]token, len(tokens))
	for i, token := range tokens {
		if modifierRE.MatchString(token) {
			res[i] = modifierToken(token)
		} else if f, err := strconv.ParseFloat(token, 64); err == nil {
			res[i] = floatToken(f)
		} else {
			res[i] = seventvEmoteToken(token)
		}
	}
	return res
}

// ParseQuery tokenizes a raw query string (as typed on the command line)
// into stack-machine tokens.
func ParseQuery(query string) []token {
	return ParseTokens(TokenRE.FindAllString(query, -1))
}

// ParseMessage extracts queries from a chat message: a whitespace-separated
// word counts as a query only when it consists entirely of tokens, so plain
// words and words with trailing junk are left alone.
func ParseMessage(message string) [][]string {
	prompts := [][]string{}
	for word := range strings.FieldsSeq(message) {
		indexes := TokenRE.FindAllIndex([]byte(word), -1)
		if len(indexes) < 2 ||
			indexes[0][0] > 0 ||
			indexes[len(indexes)-1][1] < len(word)-1 {
			continue
		}

		tokens := make([]string, len(indexes))
		for i, idx := range indexes {
			tokens[i] = word[idx[0]:idx[1]]
		}

		prompts = append(prompts, tokens)
	}
	return prompts
}
