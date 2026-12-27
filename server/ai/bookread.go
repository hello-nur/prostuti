package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrNoReader means no provider that reads PDF pages has a key.
var ErrNoReader = errors.New("reading book pages needs a Gemini key: add one in Admin → AI services")

// BookBrief is the chapter whose pages are read.
type BookBrief struct {
	Subject string
	Level   string
	Chapter string
	// Language of the notes, bn or en.
	Language string
}

// ReadsBooks reports whether there is a key for reading textbook pages.
func (c *Client) ReadsBooks() bool {
	return c.GeminiKey != "" && len(c.GeminiReaders) > 0
}

// factsTogether is how many facts stand in one paragraph, so a long section can still be cut into parts.
const factsTogether = 5

// ReadPages notes down what some pages of a textbook teach: facts in the AI's own words, never the book's sentences. It
// returns "" for pages with nothing to learn from, such as exercises.
func (c *Client) ReadPages(ctx context.Context, b BookBrief, pdf []byte) (string, error) {
	if !c.ReadsBooks() {
		return "", ErrNoReader
	}
	reader := *c
	reader.GroqKey, reader.GeminiModels = "", c.GeminiReaders

	language := "Bangla, with the exact terms the book uses and Bangla digits"
	if b.Language == "en" {
		language = "English, with the exact terms the book uses"
	}
	prompt := fmt.Sprintf(`The attached PDF has some pages of the official NCTB textbook for %s students, subject "%s". Read every page, with its tables, labelled figures and worked examples.

Make a teacher's fact sheet of what these pages teach about the chapter "%s". Exam questions will be written from the fact sheet alone, so a wrong or missing fact harms students.

1. Cover everything a board exam could ask: definitions, properties, causes and effects, steps of a process in order, differences, examples, formulas with the meaning and unit of every symbol, reactions with their conditions, constants, names, dates and numbers.
2. Write each fact as one full sentence in your OWN words that makes sense alone. Do not copy the book's sentences. Terms, formulas, names and numbers stay exactly as in the book.
3. Turn tables and labelled figures into facts. For a worked example, state the method and the formula it uses, not its story or its numbers.
4. Only what is on the pages. Add nothing from your own knowledge. If a word or number cannot be read with certainty, leave that fact out.
5. Leave out exercises, sample questions, activities, page numbers and anything that belongs to another chapter.
6. Write in %s. Never use LaTeX or backslashes: write formulas with Unicode, such as H₂SO₄, x², √, →, ×.
7. Never mention the book, a page, a figure or a table.

Return JSON: {"sections": [{"title": "the topic", "facts": ["...", "..."]}]}, in the order of the pages. If the pages have only exercises or another chapter, return {"sections": []}.`, b.Level, b.Subject, b.Chapter, language)

	var notes strings.Builder
	_, err := reader.JSON(ctx, Request{
		Purpose: PoolRead, System: "You are a careful Bangladeshi subject teacher who reads scanned textbook pages exactly.", Prompt: prompt,
		Temperature: 0.1, Reasoning: "low", Timeout: 4 * time.Minute, Careful: true, Images: []Image{{MIME: "application/pdf", Data: pdf}},
	}, func(text string) error {
		type section struct {
			Title string   `json:"title"`
			Facts []string `json:"facts"`
		}
		sections, err := decodeList[section](text, "sections")
		if err != nil {
			return err
		}
		notes.Reset()
		for _, s := range sections {
			var facts []string
			for _, f := range s.Facts {
				if f = strings.TrimSpace(f); f != "" {
					facts = append(facts, f)
				}
			}
			if len(facts) == 0 {
				continue
			}
			notes.WriteString("## " + strings.TrimSpace(s.Title) + "\n\n")
			for i, f := range facts {
				notes.WriteString(f)
				if (i+1)%factsTogether == 0 || i == len(facts)-1 {
					notes.WriteString("\n\n")
				} else {
					notes.WriteString("\n")
				}
			}
		}
		if b.Language != "en" && notes.Len() > 0 && !banglaLetters.MatchString(notes.String()) {
			return errors.New("the notes are not in Bangla")
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	return notes.String(), nil
}
