package ai

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// LessonWrite is the purpose of the calls that write a chapter's lessons.
const LessonWrite = "lesson-write"

// LessonBrief asks for the lessons of one part of a chapter.
type LessonBrief struct {
	Subject string
	Level   string
	Chapter string
	// Language of the lessons, bn or en.
	Language string
	// Facts is what the lessons may teach, and nothing else.
	Facts string
	// Before are the names of the lessons already written.
	Before []string
}

// Lesson is one part of a chapter in the reader's short Markdown, without its own name in it.
type Lesson struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// WriteLessons turns facts into lessons a student can read. A person checks them before students see them.
func (c *Client) WriteLessons(ctx context.Context, b LessonBrief) ([]Lesson, error) {
	language := "simple, natural Bangla with Bangla digits. Address the student as তুমি. Add the English term in brackets the first time a scientific term appears"
	if b.Language == "en" {
		language = "simple, natural English"
	}
	before := "This is the start of the chapter."
	if len(b.Before) > 0 {
		before = "Already written, do not repeat them: " + strings.Join(b.Before, "; ") + "."
	}
	prompt := fmt.Sprintf(`Write the lessons for one part of the chapter "%s", subject "%s", for %s students in Bangladesh. They read them on a phone instead of the textbook.

FACTS:
"""
%s
"""

%s

1. Teach every fact above, in an order that builds up, and nothing that is not there: no fact, number, date, name or example of your own that could be wrong. If something is unclear, leave it out.
2. Write 1 to 4 lessons. Each has one topic, a short clear title without a number, and 150 to 500 words.
3. Explain as a kind teacher would: say what a thing is, then why or how. Short paragraphs of 2 to 4 sentences.
4. Use this Markdown only: "### " for a small heading, **bold** for key terms, "- " bullets, "1. " steps, a table with | cells and a | --- | line for comparisons, and "> " lines for a box with one thing to remember. No other headings, links, pictures or HTML.
5. Put an empty line between blocks. Write formulas with Unicode, such as H₂SO₄, x², √, →, ×. Never use LaTeX, dollar signs or backslashes.
6. Never mention the facts, a textbook, a page, a figure or a table number.
7. Write in %s.

Return JSON: {"lessons": [{"title": "...", "body": "..."}]}.`, b.Chapter, b.Subject, b.Level, b.Facts, before, language)

	var lessons []Lesson
	_, err := c.JSON(ctx, Request{
		Purpose: LessonWrite, System: "You are a careful Bangladeshi teacher who writes clear lessons and never invents facts.", Prompt: prompt,
		Temperature: 0.4, Reasoning: "low", Timeout: 4 * time.Minute, Prefer: "gemini", Only: true, Careful: true, MaxTokens: 8000,
	}, func(text string) error {
		got, err := decodeList[Lesson](text, "lessons")
		if err != nil {
			return err
		}
		lessons = nil
		for _, l := range got {
			l.Title, l.Body = strings.TrimSpace(strings.TrimLeft(l.Title, "# ")), lessonBody(l.Body)
			if l.Title != "" && l.Body != "" {
				lessons = append(lessons, l)
			}
		}
		if len(lessons) == 0 {
			return errors.New("the AI wrote no lessons")
		}
		if b.Language != "en" {
			for _, l := range lessons {
				if !banglaLetters.MatchString(l.Body) {
					return errors.New("a lesson is not in Bangla")
				}
			}
		}

		return nil
	})

	return lessons, err
}

var (
	lessonHeading = regexp.MustCompile(`(?m)^#{1,6}\s+`)
	lessonPicture = regexp.MustCompile(`(?m)^\s*!\[.*$\n?`)
)

// lessonBody keeps a lesson from starting another one, which "## " would do, and drops pictures, whose addresses the AI
// can only make up.
func lessonBody(body string) string {
	body = strings.ReplaceAll(body, "\r\n", "\n")

	return strings.TrimSpace(lessonHeading.ReplaceAllString(lessonPicture.ReplaceAllString(body, ""), "### "))
}
