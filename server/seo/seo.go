// Package seo holds what search engines, AI assistants and shared links read about the public pages: their titles,
// descriptions and opening words. The texts come with the project (pages.json), a deploy puts them in the database, and
// admins edit them there in Admin → Search and AI.
package seo

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

//go:embed pages.json
var pagesJSON []byte

// Kind is a page, or a kind of page, whose words can be edited.
type Kind struct {
	Key string `json:"key"`
	// Name is what the admin panel calls it, and Example an address that shows it.
	Name    string `json:"name"`
	Example string `json:"example"`
	// Blanks are what its texts can hold between { and }, besides {site} and {site_bn}.
	Blanks []string `json:"blanks"`
	// Intro tells whether the page shows opening words.
	Intro bool `json:"intro"`
}

// Kinds are the pages in the order the admin panel lists them.
var Kinds = []Kind{
	{Key: "home", Name: "Home page", Example: "/", Blanks: []string{"questions", "chapters", "subjects"}, Intro: true},
	{Key: "learn", Name: "All classes and exams", Example: "/learn", Intro: true},
	{Key: "level", Name: "Each class or exam", Example: "/learn/ssc", Blanks: []string{"class", "class_en"}, Intro: true},
	{Key: "track", Name: "Each group or unit", Example: "/learn/ssc/ssc-science", Blanks: []string{"group", "group_en", "class", "class_en", "subjects"}, Intro: true},
	{Key: "subject", Name: "Each subject", Example: "/learn/ssc/ssc-science/ssc_phy", Blanks: []string{"subject", "subject_en", "group", "class", "class_en", "chapters", "questions"}, Intro: true},
	{Key: "chapter", Name: "Each chapter", Example: "/learn/ssc/ssc-science/ssc_phy/2", Blanks: []string{"chapter", "chapter_en", "number", "subject", "subject_en", "group", "class", "class_en", "questions", "shown"}, Intro: true},
	{Key: "lesson", Name: "Free lessons of each chapter", Example: "/learn/ssc/ssc-science/ssc_bio/1/lesson", Blanks: []string{"chapter", "chapter_en", "number", "subject", "subject_en", "group", "class", "class_en", "lessons"}, Intro: true},
	{Key: "papers", Name: "All past papers", Example: "/past-papers", Blanks: []string{"papers"}, Intro: true},
	{Key: "paper", Name: "Each past paper", Example: "/past-papers", Blanks: []string{"paper", "paper_en", "questions", "minutes"}, Intro: true},
	{Key: "routine", Name: "Each exam routine", Example: "/learn/ssc/ssc-science/routine", Blanks: []string{"group", "group_en", "class"}, Intro: true},
	{Key: "circulars", Name: "All circulars", Example: "/circulars", Intro: true},
	{Key: "jobs", Name: "Job circulars", Example: "/jobs", Intro: true},
	{Key: "circular", Name: "Each circular", Example: "/circulars", Blanks: []string{"circular", "circular_en", "organisation", "deadline"}},
	{Key: "guides", Name: "All exam guides", Example: "/guides", Intro: true},
	{Key: "guide", Name: "Each guide and About", Example: "/guides/bcs", Blanks: []string{"guide", "guide_en", "summary"}},
	{Key: "unit", Name: "Each admission unit", Example: "/guides/admission/du-a", Blanks: []string{"unit", "university", "questions", "minutes"}},
	{Key: "lab", Name: "3D lab", Example: "/try-lab"},
	{Key: "parents", Name: "For parents", Example: "/for-parents"},
	{Key: "teachers", Name: "For teachers", Example: "/for-teachers"},
	{Key: "help", Name: "Help", Example: "/help"},
	{Key: "contact", Name: "Contact", Example: "/contact"},
	{Key: "privacy", Name: "Privacy policy", Example: "/privacy"},
	{Key: "terms", Name: "Terms of use", Example: "/terms"},
	{Key: "register", Name: "Create account", Example: "/register"},
	{Key: "login", Name: "Sign in", Example: "/login"},
}

// KindOf is the kind with this key.
func KindOf(key string) (Kind, bool) {
	i := slices.IndexFunc(Kinds, func(k Kind) bool { return k.Key == key })
	if i < 0 {
		return Kind{}, false
	}

	return Kinds[i], true
}

// BuiltIn are the texts that come with the project, by key.
var BuiltIn = func() map[string]models.SearchPage {
	var list []models.SearchPage
	if err := json.Unmarshal(pagesJSON, &list); err != nil {
		panic(fmt.Errorf("read seo/pages.json: %w", err))
	}
	pages := map[string]models.SearchPage{}
	for _, p := range list {
		pages[p.Key] = p
	}

	return pages
}()

const cacheKey = "seo:pages"

// Pages are the texts of every page as admins left them, by key. A page the database does not have yet has its built-in
// ones.
func Pages(ctx context.Context) (map[string]models.SearchPage, error) {
	saved, err := cache.Remember(ctx, cacheKey, 10*time.Minute, func(ctx context.Context) ([]models.SearchPage, error) {
		return model.Query[models.SearchPage]().Get(ctx)
	})
	if err != nil {
		return nil, fmt.Errorf("load the search texts: %w", err)
	}
	pages := map[string]models.SearchPage{}
	for key, p := range BuiltIn {
		pages[key] = p
	}
	for _, p := range saved {
		pages[p.Key] = p
	}

	return pages, nil
}

// Save stores a page's texts. Seeded marks them as the project's own, which a later deploy may replace with newer ones.
func Save(ctx context.Context, page models.SearchPage, seeded bool) error {
	sum := ""
	if seeded {
		sum = Sum(page)
	}
	err := db.Table("search_pages").UpdateOrInsert(ctx, db.Values{"key": page.Key}, db.Values{
		"title_bn": page.TitleBn, "title_en": page.TitleEn, "description_bn": page.DescriptionBn,
		"description_en": page.DescriptionEn, "intro_bn": page.IntroBn, "intro_en": page.IntroEn,
		"file_sum": sum, "updated_at": time.Now(),
	})
	if err != nil {
		return fmt.Errorf("save the search texts of %s: %w", page.Key, err)
	}

	return cache.Forget(ctx, cacheKey)
}

// Sum tells two texts of a page apart.
func Sum(p models.SearchPage) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{p.TitleBn, p.TitleEn, p.DescriptionBn, p.DescriptionEn, p.IntroBn, p.IntroEn}, "\x00")))

	return hex.EncodeToString(sum[:])
}

// Blanks are what goes into a text's {blanks}, by name.
type Blanks map[string]string

var (
	blank = regexp.MustCompile(`\{([a-z_]*)\}`)
	// An English name beside the same Bangla one, or beside none, leaves brackets with nothing new in them.
	hollow = regexp.MustCompile(`\s*\(\s*\)`)
	spaces = regexp.MustCompile(`[ \t]{2,}`)
)

// Fill puts the values into a text's blanks. A blank with no value disappears, and so do the brackets around it.
func Fill(text string, values Blanks) string {
	for name, value := range values {
		// "Algebra (Algebra)" says it once.
		if other, ok := strings.CutSuffix(name, "_en"); ok && values[other] == value {
			text = strings.ReplaceAll(text, "({"+name+"})", "")
		}
	}
	text = blank.ReplaceAllStringFunc(text, func(found string) string { return values[found[1:len(found)-1]] })

	return strings.TrimSpace(spaces.ReplaceAllString(hollow.ReplaceAllString(text, ""), " "))
}

// Unknown lists the blanks of a text that its kind of page cannot fill.
func (k Kind) Unknown(text string) []string {
	var unknown []string
	for _, m := range blank.FindAllStringSubmatch(text, -1) {
		if name := m[1]; name != "site" && name != "site_bn" && !slices.Contains(k.Blanks, name) {
			unknown = append(unknown, m[0])
		}
	}

	return unknown
}

// Count writes a number with the commas used in Bangladesh, such as 1,43,382.
func Count(n int) string {
	digits := strconv.Itoa(n)
	if len(digits) <= 3 {
		return digits
	}
	head, tail := digits[:len(digits)-3], digits[len(digits)-3:]
	for len(head) > 2 {
		tail = head[len(head)-2:] + "," + tail
		head = head[:len(head)-2]
	}

	return head + "," + tail
}
