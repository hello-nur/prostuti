package catalog

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Cards loads the concept cards of the topics, with each picture's public address.
func Cards(ctx context.Context, topicIDs []int64) ([]models.ConceptCard, error) {
	if len(topicIDs) == 0 {
		return []models.ConceptCard{}, nil
	}
	cards, err := model.Query[models.ConceptCard]().WhereIn("topic_id", topicIDs).OrderBy("topic_id").Get(ctx)
	if err != nil {
		return nil, err
	}
	videos, err := TopicVideos(ctx, topicIDs)
	if err != nil {
		return nil, err
	}
	for i := range cards {
		cards[i].Image = ImageURL(ctx, cards[i].ImagePath)
		cards[i].Video = videos[cards[i].TopicID]
	}

	return cards, nil
}

// FreshTopics keeps the topics the student has never answered a question of outside this attempt: their cards open first.
func FreshTopics(ctx context.Context, userID, attemptID int64, topicIDs []int64) ([]int64, error) {
	if len(topicIDs) == 0 {
		return []int64{}, nil
	}
	seen, err := db.Select[int64](ctx, `select distinct q.topic_id from attempt_answers aa
		join attempts a on a.id = aa.attempt_id join questions q on q.id = aa.question_id
		where a.user_id = ? and a.id <> ? and aa.answered_at is not null and q.topic_id = any(?)`, userID, attemptID, topicIDs)
	if err != nil {
		return nil, err
	}
	done := map[int64]bool{}
	for _, id := range seen {
		done[id] = true
	}
	fresh := []int64{}
	for _, id := range topicIDs {
		if !done[id] {
			fresh = append(fresh, id)
		}
	}

	return fresh, nil
}

// SubjectCard is a topic's card with the topic and chapter it belongs to, for subject pages and offline packs.
type SubjectCard struct {
	models.ConceptCard
	Topic     string `json:"topic"`
	ChapterID int64  `json:"chapter_id"`
	Chapter   int    `json:"chapter"`
}

// SubjectCards lists the concept cards of a subject's topics in chapter order.
func SubjectCards(ctx context.Context, subjectID int64) ([]SubjectCard, error) {
	rows, err := db.Select[struct {
		TopicID   int64  `db:"topic_id"`
		Topic     string `db:"topic"`
		ChapterID int64  `db:"chapter_id"`
		Chapter   int    `db:"chapter"`
	}](ctx, `select t.id as topic_id, t.name as topic, c.id as chapter_id, c.number as chapter from concept_cards k
		join topics t on t.id = k.topic_id join chapters c on c.id = t.chapter_id
		where c.subject_id = ? order by c.number, t.name`, subjectID)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.TopicID
	}
	cards, err := Cards(ctx, ids)
	if err != nil {
		return nil, err
	}
	byTopic := map[int64]models.ConceptCard{}
	for _, c := range cards {
		byTopic[c.TopicID] = c
	}

	out := make([]SubjectCard, 0, len(rows))
	for _, row := range rows {
		out = append(out, SubjectCard{ConceptCard: byTopic[row.TopicID], Topic: row.Topic, ChapterID: row.ChapterID, Chapter: row.Chapter})
	}

	return out, nil
}
