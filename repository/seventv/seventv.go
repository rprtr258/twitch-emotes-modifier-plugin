// Package seventv is a client for the 7tv api and cdn: user emote-set
// lookup, emote name resolution with a local ttl cache, and downloads.
package seventv

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/rprtr258/xerr"
)

// without a timeout, http.Get blocks indefinitely when 7tv is unreachable
var httpClient = &http.Client{Timeout: 10 * time.Second}

type User struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	CreatedAt   int64  `json:"created_at"`
	AvatarURL   string `json:"avatar_url"`
	EmoteSets   []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Flags    int    `json:"flags"`
		Capacity int    `json:"capacity"`
	} `json:"emote_sets"`
	Editors []struct {
		ID          string `json:"id"`
		Permissions int    `json:"permissions"`
		Visible     bool   `json:"visible"`
		AddedAt     int64  `json:"added_at"`
	} `json:"editors"`
	Roles       []string `json:"roles"`
	Connections []struct {
		ID            string      `json:"id"`
		Platform      string      `json:"platform"`
		Username      string      `json:"username"`
		DisplayName   string      `json:"display_name"`
		LinkedAt      int64       `json:"linked_at"`
		EmoteCapacity int         `json:"emote_capacity"`
		EmoteSetID    interface{} `json:"emote_set_id"`
		EmoteSet      struct {
			ID         string        `json:"id"`
			Name       string        `json:"name"`
			Flags      int           `json:"flags"`
			Tags       []interface{} `json:"tags"`
			Immutable  bool          `json:"immutable"`
			Privileged bool          `json:"privileged"`
			Capacity   int           `json:"capacity"`
			Owner      interface{}   `json:"owner"`
		} `json:"emote_set"`
	} `json:"connections"`
}

type EmoteSet struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	Flags      int           `json:"flags"`
	Tags       []interface{} `json:"tags"`
	Immutable  bool          `json:"immutable"`
	Privileged bool          `json:"privileged"`
	Emotes     []struct {
		ID        string      `json:"id"`
		Name      string      `json:"name"`
		Flags     int         `json:"flags"`
		Timestamp int64       `json:"timestamp"`
		ActorID   interface{} `json:"actor_id"`
		Data      struct {
			ID        string   `json:"id"`
			Name      string   `json:"name"`
			Flags     int      `json:"flags"`
			Lifecycle int      `json:"lifecycle"`
			State     []string `json:"state"`
			Listed    bool     `json:"listed"`
			Animated  bool     `json:"animated"`
			Owner     struct {
				ID          string   `json:"id"`
				Username    string   `json:"username"`
				DisplayName string   `json:"display_name"`
				AvatarURL   string   `json:"avatar_url"`
				Style       struct{} `json:"style"`
				Roles       []string `json:"roles"`
			} `json:"owner"`
			Host struct {
				URL   string `json:"url"`
				Files []struct {
					Name       string `json:"name"`
					StaticName string `json:"static_name"`
					Width      int    `json:"width"`
					Height     int    `json:"height"`
					FrameCount int    `json:"frame_count"`
					Size       int    `json:"size"`
					Format     string `json:"format"`
				} `json:"files"`
			} `json:"host"`
		} `json:"data"`
	} `json:"emotes"`
	EmoteCount int `json:"emote_count"`
	Capacity   int `json:"capacity"`
	Owner      struct {
		ID          string   `json:"id"`
		Username    string   `json:"username"`
		DisplayName string   `json:"display_name"`
		AvatarURL   string   `json:"avatar_url"`
		Style       struct{} `json:"style"`
		Roles       []string `json:"roles"`
	} `json:"owner"`
}

// Repository talks to the 7tv api and cdn. The zero value targets the
// production endpoints; APIURL/CDNURL override them for tests.
type Repository struct {
	// APIURL is the base URL of the 7tv http api.
	APIURL string
	// CDNURL is the base URL of the 7tv emote cdn.
	CDNURL string
}

const (
	productionAPIURL = "https://7tv.io"
	productionCDNURL = "https://cdn.7tv.app"
)

func (r Repository) apiURL() string {
	if r.APIURL != "" {
		return r.APIURL
	}
	return productionAPIURL
}

func (r Repository) cdnURL() string {
	if r.CDNURL != "" {
		return r.CDNURL
	}
	return productionCDNURL
}

const (
	idsFile = "7tv-ids.json"
	// name->id mapping is user-relative and changes over time, so cached
	// resolutions are re-fetched from the api after this long
	emoteIDTTL = 24 * time.Hour
)

type emoteIDRecord struct {
	User      string    `json:"user"`
	EmoteName string    `json:"emoteName"`
	EmoteID   string    `json:"emoteID"`
	CreatedAt time.Time `json:"createdAt"`
}

// guards the single idsFile against concurrent read-modify-write
var emoteIDsMu sync.Mutex

func loadEmoteIDs() []emoteIDRecord {
	var records []emoteIDRecord
	if data, err := os.ReadFile(idsFile); err == nil {
		_ = json.Unmarshal(data, &records)
	}

	return records
}

func (r Repository) Download7tvEmote(emoteID string) ([]byte, error) {
	resp, err := httpClient.Get(fmt.Sprintf("%s/emote/%s/4x", r.cdnURL(), emoteID))
	if err != nil {
		return nil, xerr.New(
			xerr.Errors{err},
			xerr.Message("failed downloading emote"),
			xerr.Fields{"emoteID": emoteID},
		)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, xerr.New(
			xerr.Message("bad status for emote request"),
			xerr.Fields{"statusCode": resp.StatusCode},
		)
	}

	switch imageFormat := resp.Header.Get("Content-type"); imageFormat {
	case "image/webp":
		// extension = "webp"
	default:
		return nil, xerr.New(
			xerr.Message("unknown image format"),
			xerr.Fields{"imageFormat": imageFormat},
		)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return data, nil
}

func (r Repository) GetUser(userID string) (User, error) {
	userResp, err := httpClient.Get(fmt.Sprintf("%s/v3/users/%s", r.apiURL(), userID))
	if err != nil {
		return User{}, xerr.New(
			xerr.Errors{err},
			xerr.Message("failed getting 7tv user"),
			xerr.Fields{"userID": userID},
		)
	}
	defer userResp.Body.Close()

	var user User
	if err := json.NewDecoder(userResp.Body).Decode(&user); err != nil {
		return User{}, err
	}

	return user, nil
}

func (r Repository) GetEmoteSet(emoteSetID string) (EmoteSet, error) {
	userResp, err := httpClient.Get(fmt.Sprintf("%s/v3/emote-sets/%s", r.apiURL(), emoteSetID))
	if err != nil {
		return EmoteSet{}, err
	}
	defer userResp.Body.Close()

	var emoteSet EmoteSet
	if err := json.NewDecoder(userResp.Body).Decode(&emoteSet); err != nil {
		return EmoteSet{}, err
	}

	return emoteSet, nil
}

// GetEmoteID resolves an emote name to the global 7tv emote id. The name is
// user-relative, so cached resolutions expire after emoteIDTTL.
func (r Repository) GetEmoteID(userID string, emoteName string) (string, error) {
	emoteIDsMu.Lock()
	defer emoteIDsMu.Unlock()

	records := loadEmoteIDs()
	for _, record := range records {
		if record.User == userID && record.EmoteName == emoteName && time.Since(record.CreatedAt) < emoteIDTTL {
			return record.EmoteID, nil
		}
	}

	user, err := r.GetUser(userID)
	if err != nil {
		return "", xerr.New(
			xerr.Message("failed getting user, while getting emote id"),
			xerr.Errors{err},
			xerr.Fields{"emoteName": emoteName},
		)
	}

	var emoteSetID string
	for _, connection := range user.Connections {
		if connection.Platform == "TWITCH" {
			emoteSetID = connection.EmoteSet.ID
		}
	}
	if emoteSetID == "" {
		return "", xerr.New(xerr.Message("no emote set found for twitch"))
	}

	emoteSet, err := r.GetEmoteSet(emoteSetID)
	if err != nil {
		return "", err
	}

	for _, emote := range emoteSet.Emotes {
		if emote.Name != emoteName {
			continue
		}

		newRecord := emoteIDRecord{
			User:      userID,
			EmoteName: emoteName,
			EmoteID:   emote.ID,
			CreatedAt: time.Now(),
		}
		replaced := false
		for i := range records {
			if records[i].User == userID && records[i].EmoteName == emoteName {
				records[i] = newRecord
				replaced = true
				break
			}
		}
		if !replaced {
			records = append(records, newRecord)
		}

		data, err := json.Marshal(records)
		if err != nil {
			return "", err
		}

		if err := os.WriteFile(idsFile, data, 0o666); err != nil {
			return "", err
		}

		return emote.ID, nil
	}

	return "", xerr.New(
		xerr.Message("no emote found"),
		xerr.Fields{"userID": userID, "emoteName": emoteName},
	)
}
