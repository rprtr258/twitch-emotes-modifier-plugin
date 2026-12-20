// Package logic implements the stack language over 7tv emotes: the token
// grammar, the parser, and the evaluator with its content-addressed cache.
package logic

import (
	"regexp"
	"strconv"
	"strings"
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

var decimal = regexp.MustCompile(`^[0-9]+(\.[0-9]*)?$|^\.[0-9]+$`)

func isModifier(word string) bool {
	return word == "dup" || word == "swap" || opTable[modifierToken(word)] != nil
}

// ParseTokens matches complete words so channel aliases retain their spelling.
func ParseTokens(words []string) []token {
	res := make([]token, len(words))
	for i, word := range words {
		switch {
		case isModifier(word):
			res[i] = modifierToken(word)
		case decimal.MatchString(word):
			f, _ := strconv.ParseFloat(word, 64)
			res[i] = floatToken(f)
		default:
			res[i] = seventvEmoteToken(word)
		}
	}
	return res
}

func ParseQuery(query string) []token {
	return ParseTokens(strings.Fields(query))
}

// ParseMessage finds complete combinations within prose. Try each starting
// word and keep the longest prefix that reduces to a single result.
func ParseMessage(message string) [][]string {
	words := strings.Fields(message)
	var prompts [][]string
	for len(words) > 0 {
		n := combinationLength(words[:min(len(words), 40)])
		if n == 0 {
			words = words[1:]
			continue
		}
		words[n-1] = strings.TrimRight(words[n-1], "!?.")
		prompts = append(prompts, words[:n])
		words = words[n:]
	}
	return prompts
}

func combinationLength(words []string) int {
	depth, end := 0, 0
	for i, word := range words {
		op := strings.TrimRight(word, "!?.")
		if !isModifier(op) {
			if strings.ContainsAny(word, ",>") || strings.Contains(word, "://") {
				break
			}
			depth++
			continue
		}
		if depth == 0 {
			break
		}
		switch op {
		case "dup":
			depth++
		case "swap":
			if depth < 2 {
				return end
			}
		case "over", "stackx", "stacky", "stackt", "scalex", "scaley", "scalet":
			depth--
		}
		if depth == 0 {
			break
		}
		if depth == 1 {
			end = i + 1
		}
		if op != word {
			break
		}
	}
	return end
}
