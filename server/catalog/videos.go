package catalog

import (
	"context"
	"net/url"
	"regexp"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

var youTubeID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

// YouTubeID finds the video id in a YouTube link: watch, share (youtu.be), Shorts and embed links all work.
func YouTubeID(link string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	host = strings.TrimPrefix(host, "m.")
	id := ""
	switch host {
	case "youtu.be":
		id = strings.Trim(u.Path, "/")
	case "youtube.com", "youtube-nocookie.com":
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		switch {
		case len(parts) == 1 && parts[0] == "watch":
			id = u.Query().Get("v")
		case len(parts) == 2 && (parts[0] == "shorts" || parts[0] == "embed" || parts[0] == "live"):
			id = parts[1]
		}
	}
	if !youTubeID.MatchString(id) {
		return "", false
	}

	return id, true
}

// TopicVideo is the explainer a topic links to: its uploaded file when it has one, otherwise its YouTube video.
func TopicVideo(link func(*string) *string, videoURL, videoPath *string) *models.Video {
	if videoPath != nil {
		if u := link(videoPath); u != nil {
			return &models.Video{Kind: "file", URL: *u}
		}
	}
	if videoURL != nil {
		if id, ok := YouTubeID(*videoURL); ok {
			return &models.Video{Kind: "youtube", URL: "https://www.youtube.com/watch?v=" + id,
				Embed: "https://www.youtube-nocookie.com/embed/" + id}
		}
	}

	return nil
}

// TopicVideos finds the explainers of the topics that have one.
func TopicVideos(ctx context.Context, topicIDs []int64) (map[int64]*models.Video, error) {
	out := map[int64]*models.Video{}
	if len(topicIDs) == 0 {
		return out, nil
	}
	rows, err := db.Select[struct {
		ID        int64   `db:"id"`
		VideoURL  *string `db:"video_url"`
		VideoPath *string `db:"video_path"`
	}](ctx, `select id, video_url, video_path from topics where id = any(?) and (video_url is not null or video_path is not null)`, topicIDs)
	if err != nil {
		return nil, err
	}
	link := MediaLinker(ctx)
	for _, row := range rows {
		if v := TopicVideo(link, row.VideoURL, row.VideoPath); v != nil {
			out[row.ID] = v
		}
	}

	return out, nil
}
