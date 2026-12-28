package jobs

import (
	"context"

	"app/actions"
	"app/ai"
)

// topicList hands out a chapter's topics that board papers asked, each once.
type topicList struct {
	left askedTopics
	// again holds the topics to start over with, for requests about a few important ones.
	again askedTopics
}

type askedTopics []actions.AskedTopicRank

func loadTopics(ctx context.Context, chapterID int64) (*topicList, error) {
	topics, err := actions.TopicsToWrite(ctx, chapterID)

	return &topicList{left: topics}, err
}

// How many of the most asked topics count as important, and as most important.
const (
	importantTopics     = 12
	mostImportantTopics = 5
)

// focusTopics are the topics for what staff asked for: those of the years they chose, or the most asked ones.
func focusTopics(ctx context.Context, chapterID int64, f Focus) (*topicList, error) {
	if !f.set() {
		return loadTopics(ctx, chapterID)
	}
	topics, err := actions.TopicsAsked(ctx, chapterID, f.YearFrom, f.YearTo)
	if err != nil {
		return nil, err
	}
	switch f.Kind {
	case ai.FocusImportant:
		topics = topics[:min(importantTopics, len(topics))]
	case ai.FocusMost:
		topics = topics[:min(mostImportantTopics, len(topics))]
	}

	return &topicList{left: topics, again: topics}, nil
}

func (l *topicList) next(n int) askedTopics {
	if len(l.left) == 0 {
		l.left = l.again
	}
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
