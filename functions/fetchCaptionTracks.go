package functions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
)

var watchRe = regexp.MustCompile(`(?s)ytInitialPlayerResponse\s*=\s*(\{.*?\})\s*;`)

type SimpleText struct {
	SimpleText string `json:"simpleText"`
}

type captionTrack struct {
	BaseURL      string     `json:"baseUrl"`
	Name         SimpleText `json:"name"`
	LanguageCode string     `json:"languageCode"`
	Kind         string     `json:"kind"` // e.g. "asr" for auto-generated
}

type captionTracklist struct {
	CaptionTracks []captionTrack `json:"captionTracks"`
}

type playerCaptions struct {
	PlayerCaptionsTracklistRenderer captionTracklist `json:"playerCaptionsTracklistRenderer"`
}

type playerResponseCaptions struct {
	Captions playerCaptions `json:"captions"`
}

// fetchCaptionTracks scrapes the watch HTML and extracts caption track metadata.
func FetchCaptionTracks(ctx context.Context, httpc *http.Client, videoID string) ([]captionTrack, error) {
	watchURL := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, watchURL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, err := httpc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	m := watchRe.FindSubmatch(b)
	if m == nil {
		return nil, errors.New("could not locate ytInitialPlayerResponse JSON")
	}
	var pr playerResponseCaptions
	if err := json.Unmarshal(m[1], &pr); err != nil {
		return nil, fmt.Errorf("parse playerResponse: %w", err)
	}
	tracks := pr.Captions.PlayerCaptionsTracklistRenderer.CaptionTracks
	if len(tracks) == 0 {
		return nil, errors.New("no caption tracks found (video may have no captions)")
	}
	return tracks, nil
}
