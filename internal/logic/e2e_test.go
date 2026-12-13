package logic

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository/seventv"
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository/seventv/seventvtest"
)

// swapSeventv points the evaluator's 7tv client at the given repository for
// the duration of the test.
func swapSeventv(t *testing.T, repo seventv.Repository) {
	t.Helper()
	old := seventvRepo
	seventvRepo = repo
	t.Cleanup(func() { seventvRepo = old })
}

func TestProcessQueryEndToEnd(t *testing.T) {
	chdirTemp(t)
	server := seventvtest.Fake(t,
		map[string]string{
			"TrollDespair": "01TESTEMOTE000000000000000001",
			"SnowTime":     "01TESTEMOTE000000000000000002",
		},
		seventvtest.SolidAnimWebp(t),
	)
	swapSeventv(t, seventv.Repository{APIURL: server.URL, CDNURL: server.URL})

	res, err := ProcessQuery(DefaultUserID, ParseQuery("TrollDespair>revx"))
	require.NoError(t, err)
	require.Equal(t, hash("TrollDespair>revx"), res)

	_, err = os.Stat(res + ".webp")
	require.NoError(t, err, "result must be stored in the object store")

	res2, err := ProcessQuery(DefaultUserID, ParseQuery("TrollDespair,SnowTime>over"))
	require.NoError(t, err)
	require.Equal(t, hash("TrollDespair,SnowTime>over"), res2)

	// with the api down, both the ids cache and the object store make the
	// same queries succeed
	server.Close()
	res, err = ProcessQuery(DefaultUserID, ParseQuery("TrollDespair>revx"))
	require.NoError(t, err)
	require.Equal(t, hash("TrollDespair>revx"), res)

	res2, err = ProcessQuery(DefaultUserID, ParseQuery("TrollDespair,SnowTime>over"))
	require.NoError(t, err)
	require.Equal(t, hash("TrollDespair,SnowTime>over"), res2)
}

func TestProcessQueryUnknownEmote(t *testing.T) {
	chdirTemp(t)
	server := seventvtest.Fake(t, map[string]string{}, seventvtest.SolidAnimWebp(t))
	swapSeventv(t, seventv.Repository{APIURL: server.URL, CDNURL: server.URL})

	_, err := ProcessQuery(DefaultUserID, ParseQuery("NoSuchEmote>revx"))
	require.ErrorContains(t, err, "no emote found")
}
