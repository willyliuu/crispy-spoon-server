package functions

import (
	"errors"
	"net/url"
	"strings"
)

func ParseYouTubeID(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	// youtu.be/<id>
	if strings.EqualFold(u.Host, "youtu.be") {
		id := strings.Trim(u.Path, "/")
		if id == "" {
			return "", errors.New("missing video id in youtu.be url")
		}
		return id, nil
	}
	// youtube.com/watch?v=<id>
	q := u.Query().Get("v")
	if q != "" {
		return q, nil
	}
	return "", errors.New("unable to find video id; expected youtu.be/<id> or v=<id>")
}
