package logic

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"testing"

	"github.com/gen2brain/webp"
	"github.com/stretchr/testify/require"
)

// chdirTemp moves into a fresh temp dir, so the CWD-relative caches (the
// object store and 7tv-ids.json) are hermetic per test.
func chdirTemp(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
}

// writeAnim stores a small encoded animation in the object store.
func writeAnim(t *testing.T, id string, delays []int, frames ...color.RGBA) {
	t.Helper()

	images := make([]image.Image, len(frames))
	for i, c := range frames {
		frame := image.NewRGBA(image.Rect(0, 0, 2, 2))
		for j := 0; j < len(frame.Pix); j += 4 {
			frame.Pix[j+0] = c.R
			frame.Pix[j+1] = c.G
			frame.Pix[j+2] = c.B
			frame.Pix[j+3] = c.A
		}
		images[i] = frame
	}

	var buf bytes.Buffer
	require.NoError(t, webp.EncodeAll(&buf, &webp.WEBP{
		Image: images,
		Delay: delays,
	}))
	require.NoError(t, os.WriteFile(id+".webp", buf.Bytes(), 0o666))
}

func TestHashStability(t *testing.T) {
	// cache keys are an on-disk contract: they name every existing .webp
	// cache file and the committed readme example images. These digests were
	// captured from the CLI before the interpreter refactor.
	require.Equal(t, "5357f4048aa243b7de73ed39e44f6ba89d96a380", hash("TrollDespair>revx"))
	require.Equal(t, "91a7381679eb8fd7b91cea0113423041ce942140", hash("TrollDespair>scalex0.500000"))
	require.Equal(t, "0bec73feca45003e5c84ec79654f6bdd8afda75d", hash("TrollDespair,SnowTime>over"))
}

func TestProcessQueryUnary(t *testing.T) {
	chdirTemp(t)
	writeAnim(t, "aaa", []int{100}, color.RGBA{R: 255, A: 255})

	res, err := ProcessQuery(DefaultUserID, []token{
		intermediateEmoteToken("aaa"),
		modifierToken(">revx"),
	})
	require.NoError(t, err)
	require.Equal(t, hash("aaa>revx"), res)

	_, err = os.Stat(res + ".webp")
	require.NoError(t, err, "result must be stored in the object store")
}

func TestProcessQueryLinearCoefficient(t *testing.T) {
	chdirTemp(t)
	writeAnim(t, "aaa", []int{100}, color.RGBA{R: 255, A: 255})

	// tokens appear in query-text order: the float comes before the emote
	res, err := ProcessQuery(DefaultUserID, []token{
		floatToken(0.5),
		intermediateEmoteToken("aaa"),
		modifierToken(">scalex"),
	})
	require.NoError(t, err)
	require.Equal(t, hash("aaa>scalex0.500000"), res)
}

func TestProcessQueryCacheHit(t *testing.T) {
	chdirTemp(t)
	writeAnim(t, "aaa", []int{100}, color.RGBA{R: 255, A: 255})

	// pre-create the expected result with marker content: a cache hit must
	// return the id without recomputing or overwriting the stored file
	marker := []byte("cached result")
	key := hash("aaa>revx")
	require.NoError(t, os.WriteFile(key+".webp", marker, 0o666))

	res, err := ProcessQuery(DefaultUserID, []token{
		intermediateEmoteToken("aaa"),
		modifierToken(">revx"),
	})
	require.NoError(t, err)
	require.Equal(t, key, res)

	got, err := os.ReadFile(key + ".webp")
	require.NoError(t, err)
	require.Equal(t, marker, got)
}

func TestProcessQueryDupStackT(t *testing.T) {
	chdirTemp(t)
	writeAnim(t, "aaa", []int{100}, color.RGBA{R: 255, A: 255})

	res, err := ProcessQuery(DefaultUserID, []token{
		intermediateEmoteToken("aaa"),
		modifierToken(">dup"),
		modifierToken(">stackt"),
	})
	require.NoError(t, err)
	require.Equal(t, hash("aaa,aaa>stackt"), res)
}

func TestProcessQuerySwap(t *testing.T) {
	chdirTemp(t)
	writeAnim(t, "aaa", []int{100}, color.RGBA{R: 255, A: 255})
	writeAnim(t, "bbb", []int{100}, color.RGBA{G: 255, A: 255})

	// swap flips the top two items, so the stackt key has them in reverse
	res, err := ProcessQuery(DefaultUserID, []token{
		intermediateEmoteToken("aaa"),
		intermediateEmoteToken("bbb"),
		modifierToken(">swap"),
		modifierToken(">stackt"),
	})
	require.NoError(t, err)
	require.Equal(t, hash("bbb,aaa>stackt"), res)
}

func TestProcessQuerySeparator(t *testing.T) {
	chdirTemp(t)
	writeAnim(t, "aaa", []int{100}, color.RGBA{R: 255, A: 255})
	writeAnim(t, "bbb", []int{100}, color.RGBA{G: 255, A: 255})

	res, err := ProcessQuery(DefaultUserID, []token{
		intermediateEmoteToken("aaa"),
		modifierToken(","),
		intermediateEmoteToken("bbb"),
		modifierToken(">stackx"),
	})
	require.NoError(t, err)
	require.Equal(t, hash("aaa,bbb>stackx"), res)
}

func TestProcessQueryErrors(t *testing.T) {
	chdirTemp(t)

	for _, tt := range []struct {
		name   string
		tokens []token
		errMsg string
	}{
		{
			name:   "empty query",
			tokens: nil,
			errMsg: "stack has more than single item (or none)",
		},
		{
			name: "two results left",
			tokens: []token{
				intermediateEmoteToken("aaa"),
				intermediateEmoteToken("aaa"),
			},
			errMsg: "stack has more than single item (or none)",
		},
		{
			name:   "bare float is not a result",
			tokens: []token{floatToken(0.5)},
			errMsg: "result is not intermediate token",
		},
		{
			name:   "unknown modifier",
			tokens: []token{intermediateEmoteToken("aaa"), modifierToken(">nope")},
			errMsg: "unknown modifier",
		},
		{
			name:   "unary without operand",
			tokens: []token{modifierToken(">revx")},
			errMsg: "expected emote on stack",
		},
		{
			name:   "unary on float",
			tokens: []token{floatToken(0.5), modifierToken(">revx")},
			errMsg: "expected emote on stack",
		},
		{
			name:   "binary missing second operand",
			tokens: []token{intermediateEmoteToken("aaa"), modifierToken(">over")},
			errMsg: "expected emote on stack",
		},
		{
			name:   "linear missing coefficient",
			tokens: []token{intermediateEmoteToken("aaa"), modifierToken(">scalex")},
			errMsg: "tried to pop number from empty stack",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ProcessQuery(DefaultUserID, tt.tokens)
			require.ErrorContains(t, err, tt.errMsg)
		})
	}
}
