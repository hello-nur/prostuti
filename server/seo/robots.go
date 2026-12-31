package seo

import (
	"slices"
	"strings"
)

// Robot is a company's robots that do one thing, which admins allow or block together.
type Robot struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Training robots collect pages to teach an AI. The others find pages to show and link to in answers.
	Training bool `json:"training"`
	// Agents are the names robots.txt knows them by.
	Agents []string `json:"agents"`
	// Note is something to know before blocking it.
	Note string `json:"note"`
}

// Robots are the ones of AI companies. Most say they follow robots.txt; Note tells where one may not. Google Search and Bing are not here:
// without them nobody would find the site.
var Robots = []Robot{
	{Key: "openai-search", Name: "ChatGPT", Agents: []string{"OAI-SearchBot", "ChatGPT-User"}, Note: "If you block it, ChatGPT does not show the site in its answers, but it may still open a page when a person asks it to."},
	{Key: "claude-search", Name: "Claude", Agents: []string{"Claude-SearchBot", "Claude-User"}},
	{Key: "perplexity-search", Name: "Perplexity", Agents: []string{"PerplexityBot", "Perplexity-User"}, Note: "If you block it, it may still open a page when a person asks it to."},
	{Key: "exa-search", Name: "Exa, which some AI assistants search with", Agents: []string{"ExaSearchBot"}},
	{Key: "meta-search", Name: "Meta AI", Agents: []string{"Meta-WebIndexer"}},
	{Key: "duckduckgo-search", Name: "DuckDuckGo", Agents: []string{"DuckAssistBot"}},
	{Key: "mistral-search", Name: "Mistral", Agents: []string{"MistralAI-Index", "MistralAI-User"}},
	{Key: "amazon-search", Name: "Amazon", Agents: []string{"Amzn-SearchBot"}},

	{Key: "openai-training", Name: "OpenAI (GPT)", Training: true, Agents: []string{"GPTBot"}},
	{Key: "claude-training", Name: "Anthropic (Claude)", Training: true, Agents: []string{"ClaudeBot"}},
	{Key: "google-training", Name: "Google (Gemini)", Training: true, Agents: []string{"Google-Extended"}, Note: "If you block it, the Gemini app also stops using the site in its answers. Google Search does not change."},
	{Key: "apple-training", Name: "Apple", Training: true, Agents: []string{"Applebot-Extended"}},
	{Key: "meta-training", Name: "Meta", Training: true, Agents: []string{"meta-externalagent"}},
	{Key: "commoncrawl-training", Name: "Common Crawl, a collection many AI companies use", Training: true, Agents: []string{"CCBot"}},
	{Key: "mistral-training", Name: "Mistral", Training: true, Agents: []string{"MistralAI-Training"}},
	{Key: "amazon-training", Name: "Amazon", Training: true, Agents: []string{"Amazonbot"}},
	{Key: "bytedance-training", Name: "ByteDance (TikTok)", Training: true, Agents: []string{"Bytespider"}, Note: "Its company does not promise that it obeys."},
}

// RobotKeys are the keys of all Robots.
func RobotKeys() []string {
	keys := make([]string, len(Robots))
	for i, robot := range Robots {
		keys[i] = robot.Key
	}

	return keys
}

// RobotsTxt tells every robot to stay out of the signed-in, admin and API areas, and the blocked ones out of everything.
func RobotsTxt(blocked []string, sitemap string) string {
	var out strings.Builder
	out.WriteString("User-agent: *\nDisallow: /admin\nDisallow: /api/\nDisallow: /tests\nDisallow: /dashboard\nAllow: /\n")
	for _, robot := range Robots {
		if !slices.Contains(blocked, robot.Key) {
			continue
		}
		out.WriteString("\n")
		for _, agent := range robot.Agents {
			out.WriteString("User-agent: " + agent + "\n")
		}
		out.WriteString("Disallow: /\n")
	}
	out.WriteString("\nSitemap: " + sitemap + "\n")

	return out.String()
}
