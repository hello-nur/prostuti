package ai

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrNoBrowser means none of the site's models can search the web.
	ErrNoBrowser = errors.New("searching the web needs a Groq key and a gpt-oss model in GROQ_MODELS")
	// ErrNoPaper means no page was found that is about one whole paper of the board and year.
	ErrNoPaper = errors.New("no page with this board's paper of this year was found")
)

// PaperBrief names one board's paper of one year.
type PaperBrief struct {
	Exam      string // SSC or HSC
	Subject   string
	SubjectBn string
	Board     string
	Year      int
	Chapters  []PaperChapter
}

// PaperChapter is a chapter of the subject, with the topics known already so the same topic keeps one name.
type PaperChapter struct {
	Number int
	Name   string
	Topics []string
}

// PaperTopics are what a paper asked, by chapter, and the page that shows it. The questions themselves are not taken:
// their wording belongs to others.
type PaperTopics struct {
	URL    string       `json:"url"`
	Title  string       `json:"-"`
	Topics []PaperTopic `json:"topics"`
	// Steps say what the AI searched for and which lines of each page it saw, and Tokens what that took.
	Steps  []string `json:"-"`
	Tokens int      `json:"-"`
}

type PaperTopic struct {
	Chapter int    `json:"chapter"`
	Topic   string `json:"topic"`
}

// page is one the AI saw while it searched.
type page struct {
	title, url string
}

// boardNames are how pages write each board, in Bangla and in its older and newer English spellings.
var boardNames = map[string][]string{
	"Dhaka": {"ঢাকা", "dhaka"}, "Rajshahi": {"রাজশাহী", "rajshahi"}, "Cumilla": {"কুমিল্লা", "cumilla", "comilla"},
	"Jashore": {"যশোর", "jashore", "jessore"}, "Chattogram": {"চট্টগ্রাম", "chattogram", "chittagong"},
	"Barishal": {"বরিশাল", "barishal", "barisal"}, "Sylhet": {"সিলেট", "sylhet"}, "Dinajpur": {"দিনাজপুর", "dinajpur"},
	"Mymensingh": {"ময়মনসিংহ", "mymensingh"},
}

var examNames = map[string][]string{"SSC": {"এসএসসি", "ssc"}, "HSC": {"এইচএসসি", "hsc"}}

var (
	banglaDigits = strings.NewReplacer("০", "0", "১", "1", "২", "2", "৩", "3", "৪", "4", "৫", "5", "৬", "6", "৭", "7", "৮", "8", "৯", "9", "য়", "য়")
	fourDigits   = regexp.MustCompile(`\d+`)
)

func plain(s string) string { return strings.ToLower(banglaDigits.Replace(s)) }

// shows reports whether a page's title names this exam, this board and this year, and no other board or year. Some sites put
// board names on questions that no board asked, so a tag inside a page proves nothing; the page of a whole paper does.
func (b PaperBrief) shows(title string) bool {
	title = plain(title)
	names := func(list []string) bool {
		return slices.ContainsFunc(list, func(n string) bool { return strings.Contains(title, plain(n)) })
	}
	if !names(examNames[b.Exam]) || !names(boardNames[b.Board]) {
		return false
	}
	for board, list := range boardNames {
		if board != b.Board && names(list) {
			return false
		}
	}
	found := false
	for _, n := range fourDigits.FindAllString(title, -1) {
		if len(n) != 4 {
			continue
		}
		if n != strconv.Itoa(b.Year) {
			return false
		}
		found = true
	}

	return found
}

// address is a page's address in one form: models write Bangla ones with or without percent signs.
func address(link string) string {
	link = strings.TrimSpace(link)
	if plain, err := url.PathUnescape(link); err == nil {
		link = plain
	}
	link = strings.TrimPrefix(strings.TrimPrefix(link, "https://"), "http://")

	return strings.ToLower(strings.TrimRight(strings.TrimPrefix(link, "www."), "/"))
}

// proof finds the page the topics came from among those the AI really opened, if it is about this paper. When the answer
// garbles the address, the only page that was opened is meant.
func (b PaperBrief) proof(answer string, found []page, opened []string) (page, bool) {
	var read []string
	for _, o := range opened {
		if !slices.Contains(read, address(o)) {
			read = append(read, address(o))
		}
	}
	at := address(answer)
	if !slices.Contains(read, at) {
		if len(read) != 1 || at == "" {
			return page{}, false
		}
		at = read[0]
	}
	for _, p := range found {
		if address(p.url) == at && strings.HasPrefix(p.url, "http") && b.shows(p.title) {
			return p, true
		}
	}

	return page{}, false
}

// longestTopic is in letters: more is a question, not a topic.
const longestTopic = 70

// ReadPaper searches the web for one board paper's multiple-choice questions and notes which topics it asked.
func (c *Client) ReadPaper(ctx context.Context, b PaperBrief) (PaperTopics, error) {
	var chapters strings.Builder
	numbers := map[int]bool{}
	for _, ch := range b.Chapters {
		numbers[ch.Number] = true
		fmt.Fprintf(&chapters, "%d. %s", ch.Number, ch.Name)
		if len(ch.Topics) > 0 {
			fmt.Fprintf(&chapters, " (known topics: %s)", strings.Join(ch.Topics, "; "))
		}
		chapters.WriteString("\n")
	}
	board := boardNames[b.Board][0]
	prompt := fmt.Sprintf(`Search the web for the multiple-choice (MCQ, বহুনির্বাচনি) paper of this Bangladesh board exam: %[1]s %[2]d, %[3]s Board, subject %[4]s (%[5]s). First search: %[1]s %[2]d %[6]s বোর্ড %[5]s প্রশ্ন. If no title in the results names this board and this year, search once more: %[4]s MCQ question %[1]s %[2]d %[3]s Board.
Open ONE page whose title names this board, this year and this subject, and which shows the paper's questions. If that page does not show them, open one other. Never use a page that mixes several boards or years.
For each multiple-choice question of the paper, say which chapter it is from and its topic:
- chapter is the number from the list below; leave out a question that fits none of them.
- topic is the idea tested, 2 to 7 words in %[7]s in the terms of the NCTB textbook, in your own words. Never copy the question, its options or its answer. Use a known topic's exact name when it is the same idea.
Chapters:
%[8]s
Topics must come from the questions on the page, never from what you know of the chapter.
Answer with JSON only: {"url": "address of the page you used", "topics": [{"chapter": 1, "topic": "..."}]}. If you found no such page, answer {"url": "", "topics": []}.`,
		b.Exam, b.Year, b.Board, b.Subject, b.SubjectBn, board, b.language(), chapters.String())

	var out PaperTopics
	var found []page
	var opened, steps []string
	used := 0
	_, err := c.JSON(ctx, Request{
		Purpose: "read-paper", System: "You study the past papers of Bangladesh's education boards. You report only what a page you opened shows.",
		Prompt: prompt, Reasoning: "low", Timeout: 2 * time.Minute, Prefer: "groq", Only: true, Careful: true, MaxTokens: 4000,
		browse: func(tools []browserTool, tokens int) {
			found, opened = seen(tools)
			steps, used = trail(tools), used+tokens
		},
	}, func(text string) error {
		out = PaperTopics{}
		return decode(text, &out)
	})
	if err != nil {
		return PaperTopics{}, err
	}
	out.Steps, out.Tokens = steps, used
	proof, ok := b.proof(out.URL, found, opened)
	if !ok {
		return PaperTopics{Steps: steps, Tokens: used}, noPaper(out.URL, found, opened)
	}
	out.URL, out.Title = proof.url, proof.title

	var kept []PaperTopic
	for _, t := range out.Topics {
		t.Topic = strings.TrimSpace(t.Topic)
		if numbers[t.Chapter] && t.Topic != "" && len([]rune(t.Topic)) <= longestTopic && !strings.ContainsAny(t.Topic, "?\\") && !slices.Contains(kept, t) {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		return PaperTopics{Steps: steps, Tokens: used}, ErrNoPaper
	}
	out.Topics = kept

	return out, nil
}

// noPaper is ErrNoPaper with the titles of the pages that were opened, so staff can see what was turned down.
func noPaper(answer string, found []page, opened []string) error {
	var titles []string
	for _, p := range found {
		if slices.ContainsFunc(opened, func(o string) bool { return address(o) == address(p.url) }) && !slices.Contains(titles, p.title) {
			titles = append(titles, p.title)
		}
	}
	if len(titles) == 0 {
		return ErrNoPaper
	}

	if answer == "" {
		return fmt.Errorf("%w; opened, but without questions the AI could read: %s", ErrNoPaper, strings.Join(titles, " | "))
	}

	return fmt.Errorf("%w; opened: %s", ErrNoPaper, strings.Join(titles, " | "))
}

func (b PaperBrief) language() string {
	if strings.HasPrefix(b.Subject, "English") {
		return "English"
	}

	return "Bangla"
}

// openedPage is the address line that starts a page the browser opened.
var openedPage = regexp.MustCompile(`(?m)^L\d+: (https?://\S+)`)

// browserTool is one step of Groq's browser search.
type browserTool struct {
	Name          string `json:"name"`
	Arguments     string `json:"arguments"`
	Output        string `json:"output"`
	SearchResults struct {
		Results []struct {
			Title string `json:"title"`
			URL   string `json:"url"`
		} `json:"results"`
	} `json:"search_results"`
}

// line is a numbered line of an opened page.
var line = regexp.MustCompile(`(?m)^L(\d+): `)

// trail describes each step in short.
func trail(tools []browserTool) []string {
	out := make([]string, len(tools))
	for i, t := range tools {
		out[i] = fmt.Sprintf("%s %s", t.Name, t.Arguments)
		if lines := line.FindAllStringSubmatch(t.Output, -1); len(lines) > 0 {
			out[i] += fmt.Sprintf(" lines %s to %s", lines[0][1], lines[len(lines)-1][1])
		}
	}

	return out
}

// seen lists the search results with their titles, and the addresses of the pages that were opened.
func seen(tools []browserTool) (found []page, opened []string) {
	for _, t := range tools {
		switch t.Name {
		case "browser.search":
			for _, r := range t.SearchResults.Results {
				found = append(found, page{r.Title, r.URL})
			}
		case "browser.open":
			if m := openedPage.FindStringSubmatch(t.Output); m != nil {
				opened = append(opened, m[1])
			}
		}
	}

	return found, opened
}
