package arrivals

import (
	"net/url"
	"testing"
)

func TestSourceOf(t *testing.T) {
	for _, c := range []struct{ address, referer, want string }{
		{"/", "https://www.google.com/", "google"},
		{"/", "https://www.google.com.bd/", "google"},
		{"/", "android-app://com.google.android.googlequicksearchbox/", "google"},
		{"/", "https://gemini.google.com/app", "gemini"},
		{"/", "https://accounts.google.com/", ""},
		{"/", "https://chatgpt.com/", "chatgpt"},
		{"/learn?utm_source=chatgpt.com", "", "chatgpt"},
		{"/learn?utm_source=newsletter", "", ""},
		{"/", "https://claude.ai/chat/1", "claude"},
		{"/", "https://notgoogle.com/", "other"},
		{"/", "https://prostuti.tech/learn", ""},
		{"/", "https://www.prostuti.tech/learn", ""},
		{"/", "", ""},
		{"/", "::bad", ""},
	} {
		address, err := url.Parse(c.address)
		if err != nil {
			t.Fatal(err)
		}
		if got := SourceOf(address, c.referer, "prostuti.tech"); got != c.want {
			t.Errorf("%s from %q is %q, want %q", c.address, c.referer, got, c.want)
		}
	}
}

func TestRobotOf(t *testing.T) {
	for agent, want := range map[string]string{
		"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)":                                             "Googlebot",
		"Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; bingbot/2.0; +http://www.bing.com/bingbot.htm) Chrome": "bingbot",
		"Mozilla/5.0 (compatible; ClaudeBot/1.0; +claudebot@anthropic.com)":                                                    "ClaudeBot",
		"Mozilla/5.0 (compatible; Claude-SearchBot/1.0)":                                                                       "Claude-SearchBot",
		"Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/143.0 Mobile Safari/537.36":                                 "",
		"": "",
	} {
		if got := RobotOf(agent); got != want {
			t.Errorf("%q is %q, want %q", agent, got, want)
		}
	}
}
