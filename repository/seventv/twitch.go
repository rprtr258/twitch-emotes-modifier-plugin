package seventv

import (
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/pkg/errors"
)

var validID = regexp.MustCompile(`^[a-zA-Z0-9]{1,32}$`)

// TwitchEmotes uses a numeric Twitch room ID, not a 7TV user ID. The
// connection includes the active set with the channel's local aliases.
func (r Repository) TwitchEmotes(roomID string) (map[string]string, error) {
	resp, err := httpClient.Get(r.apiURL() + "/v3/users/twitch/" + roomID)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.Errorf("7TV channel lookup: %s", resp.Status)
	}

	var connection struct {
		Set struct {
			Emotes []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"emotes"`
		} `json:"emote_set"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&connection); err != nil {
		return nil, err
	}

	ids := make(map[string]string, len(connection.Set.Emotes))
	for _, emote := range connection.Set.Emotes {
		// IDs become file names in the local object store.
		if validID.MatchString(emote.ID) {
			ids[emote.Name] = emote.ID
		}
	}
	return ids, nil
}
