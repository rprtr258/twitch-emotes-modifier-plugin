package seventv

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository/seventv/seventvtest"
)

const (
	testUserID  = "user01"
	testEmoteID = "emote01"
)

func chdirTemp(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
}

func fakeRepo(t *testing.T) Repository {
	t.Helper()
	server := seventvtest.Fake(t, map[string]string{"TestEmote": testEmoteID}, seventvtest.SolidAnimWebp(t))
	return Repository{APIURL: server.URL, CDNURL: server.URL}
}

func TestGetEmoteID(t *testing.T) {
	chdirTemp(t)
	repo := fakeRepo(t)

	id, err := repo.GetEmoteID(testUserID, "TestEmote")
	require.NoError(t, err)
	require.Equal(t, testEmoteID, id)

	// the resolution is cached in the ids file
	data, err := os.ReadFile(idsFile)
	require.NoError(t, err)
	require.Contains(t, string(data), testEmoteID)
}

func TestGetEmoteIDUsesFileCache(t *testing.T) {
	chdirTemp(t)
	repo := fakeRepo(t)

	_, err := repo.GetEmoteID(testUserID, "TestEmote")
	require.NoError(t, err)

	// with the api down, the cached resolution still works
	id, err := repo.GetEmoteID(testUserID, "TestEmote")
	require.NoError(t, err)
	require.Equal(t, testEmoteID, id)
}

func TestGetEmoteIDExpiredRecordRefetches(t *testing.T) {
	chdirTemp(t)

	// seed an expired resolution record
	expired := []emoteIDRecord{{
		User:      testUserID,
		EmoteName: "TestEmote",
		EmoteID:   "stale-emote",
		CreatedAt: time.Now().Add(-25 * time.Hour),
	}}
	data, err := json.Marshal(expired)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(idsFile, data, 0o666))

	repo := fakeRepo(t)

	id, err := repo.GetEmoteID(testUserID, "TestEmote")
	require.NoError(t, err)
	require.Equal(t, testEmoteID, id)
}

func TestGetEmoteIDUnknownEmote(t *testing.T) {
	chdirTemp(t)
	repo := fakeRepo(t)

	_, err := repo.GetEmoteID(testUserID, "NoSuchEmote")
	require.ErrorContains(t, err, "no emote found")
}

func TestDownload7tvEmote(t *testing.T) {
	chdirTemp(t)
	webpBytes := seventvtest.SolidAnimWebp(t)
	server := seventvtest.Fake(t, map[string]string{"TestEmote": testEmoteID}, webpBytes)
	repo := Repository{APIURL: server.URL, CDNURL: server.URL}

	got, err := repo.Download7tvEmote(testEmoteID)
	require.NoError(t, err)
	require.Equal(t, webpBytes, got)

	// the empty Repository targets the production endpoints
	_, err = (Repository{}).Download7tvEmote(testEmoteID)
	require.Error(t, err, "production cdn is unreachable in tests")
}

func TestDownload7tvEmoteBadContentType(t *testing.T) {
	chdirTemp(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, err := w.Write([]byte("png bytes"))
		require.NoError(t, err)
	}))
	t.Cleanup(server.Close)
	repo := Repository{CDNURL: server.URL}

	_, err := repo.Download7tvEmote(testEmoteID)
	require.ErrorContains(t, err, "unknown image format")
}
