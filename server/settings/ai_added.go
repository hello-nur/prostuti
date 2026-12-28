package settings

import (
	"net"
	"net/url"
	"slices"
	"strings"
)

// AddedAI is a service an admin added on the AI services page, such as ChatGPT. It speaks OpenAI's chat completions
// format, which most AI companies offer.
type AddedAI struct {
	// Key names the service in the database. It is made once and never used again, so a key saved for a service that was
	// removed can never reach another one.
	Key   string `json:"key"`
	Title string `json:"title"`
	// Address is what /chat/completions is added to. It never changes: keys saved for one address must not go to another.
	Address string `json:"address"`
	Model   string `json:"model"`
	// MoreModels are asked in this order when Model fails. Only a free service has them, because the prices are for one model.
	MoreModels []string `json:"more_models"`
	// Photos says whether the model reads pictures.
	Photos bool `json:"photos"`
	// Input and Output are the prices in US dollars for a million tokens, and MonthlyDollars the most the site's key may
	// spend in a calendar month. A free service has no prices and no such limit.
	Input          float64 `json:"input"`
	Output         float64 `json:"output"`
	MonthlyDollars float64 `json:"monthly_dollars"`
	// NoKey says that a free service also answers the site without a key, such as Kilo's free models.
	NoKey bool `json:"no_key"`
	// APIKey is the site's key.
	APIKey  string    `json:"api_key"`
	Service AIService `json:"service"`
}

// NamedAI is one service with the name people know it by.
type NamedAI struct {
	Key   string
	Title string
	AIService
}

// AllAI lists every service, built in and added, in the order the admin page and students see them.
func (s Settings) AllAI() []NamedAI {
	saved := s.AIServices()
	list := []NamedAI{{Groq, "Groq", saved.Groq}, {Gemini, "Gemini", saved.Gemini}, {Claude, "Claude", saved.Claude}}
	for _, a := range s.AddedAI {
		list = append(list, NamedAI{a.Key, a.Title, a.Service})
	}

	return list
}

// FindAI returns one service by its key.
func (s Settings) FindAI(key string) (NamedAI, bool) {
	all := s.AllAI()
	if i := slices.IndexFunc(all, func(a NamedAI) bool { return a.Key == key }); i >= 0 {
		return all[i], true
	}

	return NamedAI{}, false
}

// SiteWork reports whether the site's own work, such as filling question pools, may use a service. Claude and added
// services may cost money with every request, so only people an admin gave them to use them.
func SiteWork(service string) bool {
	return service == Groq || service == Gemini
}

// AIAddressProblem says why text cannot be the address of an AI service, or "". Keys are sent there, so it has to be a
// public website over HTTPS and not something inside the server's own network.
func AIAddressProblem(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "Copy the address from the company's API guide. It looks like https://api.openai.com/v1."
	}
	host := strings.ToLower(u.Hostname())
	inside := slices.ContainsFunc([]string{".localhost", ".local", ".internal", ".lan"}, func(end string) bool { return strings.HasSuffix(host, end) })
	if net.ParseIP(host) != nil || !strings.Contains(host, ".") || inside {
		return "This address is not a public website."
	}

	return ""
}
