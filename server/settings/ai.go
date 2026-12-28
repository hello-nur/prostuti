package settings

import "slices"

// The AI services the site can work with.
const (
	Groq   = "groq"
	Gemini = "gemini"
	Claude = "claude"
)

// AIServiceNames are the services in the order the admin page and students see them.
var AIServiceNames = []string{Groq, Gemini, Claude}

// AIServices is what an admin chose for each service.
type AIServices struct {
	Groq   AIService `json:"groq"`
	Gemini AIService `json:"gemini"`
	Claude AIService `json:"claude"`
}

// AIService sets who may use one service, and tells students how to get a key for it.
type AIService struct {
	// On is off for a service nobody uses: not staff, not students, not background work.
	On bool `json:"on"`
	// Free says whether the service gives keys that cost nothing.
	Free bool `json:"free"`
	// OwnKeys shows the service to students, who can then add a key of their own.
	OwnKeys bool `json:"own_keys"`

	// Students, Teachers (with all other staff) and People, by user id, may use the site's own key for what they ask AI.
	Students bool    `json:"students"`
	Teachers bool    `json:"teachers"`
	People   []int64 `json:"people"`
	// AdultsOnly keeps Students to those the site knows are 18 or older. People an admin picked by name still count.
	AdultsOnly bool `json:"adults_only"`
	// PerDay is how many requests one person may send on the site's key in 24 hours; 0 means no limit.
	PerDay int `json:"per_day"`

	// KeyURL is the page where a key is made, and Steps say how, one step a line.
	KeyURL  string `json:"key_url"`
	StepsEn string `json:"steps_en"`
	StepsBn string `json:"steps_bn"`
}

// Lets reports whether this person may use the site's key of the service. adult says that the site knows they are 18 or older.
func (s AIService) Lets(userID int64, staff, adult bool) bool {
	return s.On && (staff && s.Teachers || !staff && s.Students && (adult || !s.AdultsOnly) || slices.Contains(s.People, userID))
}

// AILimits is how much AI people may use in 24 hours on the site's keys, all of the site's AI features together. One
// tutor question, practice set, photo or marked answer is one request, and 0 means no limit.
type AILimits struct {
	Students int `json:"students"`
	// Plus is for students who have Prostuti Plus; 0 gives them the free limit.
	Plus int `json:"plus"`
	// Teachers are all staff.
	Teachers int           `json:"teachers"`
	People   []PersonLimit `json:"people"`
}

// PersonLimit is one person's own limit. It takes the place of every other daily limit they have.
type PersonLimit struct {
	ID     int64 `json:"id"`
	PerDay int   `json:"per_day"`
}

// For returns a person's limit, and whether an admin set it for them alone.
func (l AILimits) For(userID int64, staff bool) (perDay int, own bool) {
	if i := slices.IndexFunc(l.People, func(p PersonLimit) bool { return p.ID == userID }); i >= 0 {
		return l.People[i].PerDay, true
	}
	if staff {
		return l.Teachers, false
	}

	return l.Students, false
}

// ForPlus returns the limit of a student with Plus, which is never below the free one.
func (l AILimits) ForPlus() int {
	if l.Students == 0 {
		return 0
	}

	return max(l.Plus, l.Students)
}

// Get returns one service by its name.
func (a *AIServices) Get(name string) *AIService {
	switch name {
	case Groq:
		return &a.Groq
	case Gemini:
		return &a.Gemini
	case Claude:
		return &a.Claude
	}

	return &AIService{}
}

// AIServices returns the saved services. A site that has not saved them yet keeps working as it did before it could: Groq
// keys for students, and the site's Groq and Gemini keys for everyone when they are shared.
func (s Settings) AIServices() AIServices {
	if s.AI != nil {
		return *s.AI
	}
	services := DefaultAIServices()
	for _, service := range []*AIService{&services.Groq, &services.Gemini} {
		service.Students, service.Teachers = s.ShareSiteAI, s.ShareSiteAI
	}

	return services
}

// DefaultAIServices has Claude switched off, because each request to it costs money.
func DefaultAIServices() AIServices {
	return AIServices{
		Groq: AIService{
			On: true, Free: true, OwnKeys: true, People: []int64{}, KeyURL: "https://console.groq.com/keys",
			StepsEn: "Sign in with Google.\nClick “Create API Key” and give it any name.\nCopy the key. It starts with gsk_.",
			StepsBn: "Google দিয়ে সাইন ইন করো।\n“Create API Key” চাপো এবং যেকোনো একটি নাম দাও।\nকী-টি কপি করো। এটি gsk_ দিয়ে শুরু হয়।",
		},
		Gemini: AIService{
			On: true, Free: true, People: []int64{}, KeyURL: "https://aistudio.google.com/apikey",
			StepsEn: "Sign in with Google.\nClick “Create API key”.\nCopy the key.",
			StepsBn: "Google দিয়ে সাইন ইন করো।\n“Create API key” চাপো।\nকী-টি কপি করো।",
		},
		Claude: AIService{
			People: []int64{}, PerDay: 50, KeyURL: "https://platform.claude.com/settings/keys",
			StepsEn: "Make an account and sign in.\nOpen Billing and buy credit. The smallest amount is 5 US dollars, and it needs a card that pays in dollars.\nOpen API keys and click “Create Key”.\nCopy the key. It starts with sk-ant-.",
			StepsBn: "একটি অ্যাকাউন্ট খুলে সাইন ইন করো।\nBilling খুলে ক্রেডিট কেনো। সবচেয়ে কম ৫ মার্কিন ডলার, আর ডলারে পেমেন্ট হয় এমন কার্ড লাগে।\nAPI keys খুলে “Create Key” চাপো।\nকী-টি কপি করো। এটি sk-ant- দিয়ে শুরু হয়।",
		},
	}
}
