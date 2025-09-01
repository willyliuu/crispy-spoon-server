package functions

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// JSON3 segment (compact form). We only use a small subset.
type json3Event struct {
	TStartMs int64 `json:"tStartMs"`
	DurMs    int64 `json:"dDurationMs"`
	Segs     []struct {
		UTF8 string `json:"utf8"`
	} `json:"segs"`
}

type json3Root struct {
	Events []json3Event `json:"events"`
}

func DownloadJSON3(ctx context.Context, httpc *http.Client, baseURL string) ([]map[string]interface{}, error) {
	// Force JSON3 format for easier parsing: add fmt=json3 parameter if not present
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	if q.Get("fmt") == "" {
		q.Set("fmt", "json3")
	}
	u.RawQuery = q.Encode()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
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
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("caption fetch failed: %s", resp.Status)
	}

	var root json3Root
	if err := json.Unmarshal(b, &root); err != nil {
		return nil, fmt.Errorf("parse json3: %w", err)
	}

	out := make([]map[string]interface{}, 0, len(root.Events))
	for _, ev := range root.Events {
		if len(ev.Segs) == 0 {
			continue
		}
		textParts := make([]string, 0, len(ev.Segs))
		for _, s := range ev.Segs {
			textParts = append(textParts, s.UTF8)
		}
		text := strings.TrimSpace(strings.Join(textParts, ""))
		if text == "" {
			continue
		}
		out = append(out, map[string]interface{}{
			"tStartMs": ev.TStartMs,
			"durMs":    ev.DurMs,
			"text":     text,
		})
	}
	return out, nil
}
