package logic

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseTokens(t *testing.T) {
	tokens := ParseTokens([]string{">revx", "0.5", "TrollDespair", ","})
	require.Equal(t, []token{
		modifierToken(">revx"),
		floatToken(0.5),
		seventvEmoteToken("TrollDespair"),
		modifierToken(","),
	}, tokens)
}

func TestParseQuery(t *testing.T) {
	require.Equal(t, []token{
		floatToken(0.5),
		seventvEmoteToken("TrollDespair"),
		modifierToken(">scalex"),
	}, ParseQuery("0.5TrollDespair>scalex"))
	// emote names are alphanumeric, so trailing digits glue onto the name:
	// an explicit coefficient must contain a dot to stay a separate token
	require.Equal(t, []token{seventvEmoteToken("DIESOFCRINGE2")},
		ParseQuery("DIESOFCRINGE2"))
}

func TestParseMessage(t *testing.T) {
	require.Equal(t, [][]string{
		{"TrollDespair", ",", "SnowTime", ">over"},
		{"JailTime", ",", "peepoClap", ">stackx"},
	}, ParseMessage("TrollDespair,SnowTime>over JailTime,peepoClap>stackx"))
	// plain words and single tokens are not queries
	require.Empty(t, ParseMessage("hello world TrollDespair >revx"))
	// words with junk around the query are left alone, except a single
	// trailing character: the original boundary check compares the last
	// token end with len(word)-1, so one trailing char (e.g. "!") is tolerated
	require.Equal(t, [][]string{
		{"TrollDespair", ",", "SnowTime", ">over"},
	}, ParseMessage("look TrollDespair,SnowTime>over! nice"))
	require.Empty(t, ParseMessage("look TrollDespair,SnowTime>over!! nice"))
}
