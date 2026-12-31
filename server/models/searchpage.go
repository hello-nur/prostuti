package models

import "time"

// SearchPage is what search engines, AI assistants and shared links say about one page of the site, or one kind of page
// such as every chapter. The texts hold blanks such as {chapter}, which package seo fills in.
type SearchPage struct {
	ID            int64  `json:"-"`
	Key           string `json:"key"`
	TitleBn       string `json:"title_bn"`
	TitleEn       string `json:"title_en"`
	DescriptionBn string `json:"description_bn"`
	DescriptionEn string `json:"description_en"`
	// IntroBn and IntroEn are words on the page itself, for the pages that show them.
	IntroBn string `json:"intro_bn"`
	IntroEn string `json:"intro_en"`
	// FileSum tells which of the project's own texts the row was last given. A row whose words no longer match it was
	// edited by an admin, and a deploy leaves it alone.
	FileSum   string    `json:"-"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SearchOverride is one page, by its main address, with search words of its own or hidden from search engines. An empty
// text leaves the one every page of its kind has.
type SearchOverride struct {
	ID            int64     `json:"id"`
	Path          string    `json:"path"`
	TitleBn       string    `json:"title_bn"`
	TitleEn       string    `json:"title_en"`
	DescriptionBn string    `json:"description_bn"`
	DescriptionEn string    `json:"description_en"`
	Hidden        bool      `json:"hidden"`
	UpdatedAt     time.Time `json:"updated_at"`
}
