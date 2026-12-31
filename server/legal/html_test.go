package legal

import "testing"

func TestHTMLDrawsALegalTextSafely(t *testing.T) {
	got := HTML("Hello **{site}**\nagain\n\n## Paid plans {#paid-plans}\n- one\n- [mail](mailto:a@b.c)\n\n[bad](javascript:alert) <script>", "A&B")
	want := "<p>Hello <strong>A&amp;B</strong><br>again</p>\n<h2 id=\"paid-plans\">Paid plans</h2>\n<ul><li>one</li><li><a href=\"mailto:a@b.c\">mail</a></li></ul>\n<p>[bad](javascript:alert) &lt;script&gt;</p>\n"
	if string(got) != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
