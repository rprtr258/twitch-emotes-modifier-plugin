package logic

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseQuery(t *testing.T) {
	require.Equal(t, []token{
		floatToken(0.5),
		seventvEmoteToken("забыл"),
		modifierToken("scalex"),
		seventvEmoteToken("revx2"),
		modifierToken("over"),
	}, ParseQuery("  0.5   забыл\tscalex revx2 over  "))
	require.Equal(t, []token{seventvEmoteToken("Cat,Dog>over")}, ParseQuery("Cat,Dog>over"))
	require.Equal(t, []token{seventvEmoteToken("NaN"), modifierToken("gray")}, ParseQuery("NaN gray"))
}

func TestParseMessage(t *testing.T) {
	require.Equal(t, [][]string{
		{"TrollDespair", "SnowTime", "over"},
		{"забыл", "dup", "revx", "stackx"},
	}, ParseMessage("look TrollDespair  SnowTime over забыл dup revx stackx! nice"))
	require.Equal(t, [][]string{{"0.5", "Cat", "scalex", "Dog", "stackx"}},
		ParseMessage("hey 0.5 Cat scalex Dog stackx"))
	require.Empty(t, ParseMessage("hello world TrollDespair>revx"))
	require.Empty(t, ParseMessage("Cat,Dog over"))
	require.Empty(t, ParseMessage("look Cat grayish"))
}
