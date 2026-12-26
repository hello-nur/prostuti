package jobs

import (
	"context"

	"app/actions"
	"app/ai"
)

// topicList hands out a chapter's topics that board papers asked, each once.
type topicList struct {
	left askedTopics
}

type askedTopics []actions.AskedTopicRank

func loadTopics(ctx context.Context, chapterID int64) (*topicList, error) {
	topics, err := actions.TopicsToWrite(ctx, chapterID)

	return &topicList{left: topics}, err
}

func (l *topicList) next(n int) askedTopics {
	n = min(n, len(l.left))
	out := l.left[:n]
	l.left = l.left[n:]

	return out
}

func (t askedTopics) names() []string {
	out := make([]string, len(t))
	for i, topic := range t {
		out[i] = topic.Name
	}

	return out
}

// id is the topic a draft is about, or nil when it is about none of them.
func (t askedTopics) id(d ai.Draft) *int64 {
	if d.Topic < 1 || d.Topic > len(t) {
		return nil
	}

	return &t[d.Topic-1].ID
}

// alike are the chapter's questions most like each of the drafts, for the examiner to compare them with.
func alike(drafts []ai.Draft, existing []string) []string {
	own := map[string]bool{}
	for _, d := range drafts {
		own[d.Question] = true
	}
	var out []string
	for _, d := range drafts {
		n := 0
		for _, q := range ai.About(d.Question, existing) {
			if n == 3 {
				break
			}
			if !own[q] {
				own[q] = true
				out = append(out, q)
				n++
			}
		}
	}

	return recent(out, len(out))
}
