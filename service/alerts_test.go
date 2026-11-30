package service_test

import (
	"strings"
	"testing"

	"github.com/dfryer1193/goblog/service"
)

func TestEachKindOfAlertRendersWithItsGlyphAndKindAsItsTitle(t *testing.T) {
	kinds := []struct{ marker, class, glyph, title string }{
		{"NOTE", "note", "◉", "Note"},
		{"TIP", "tip", "➜", "Tip"},
		{"IMPORTANT", "important", "‼", "Important"},
		{"WARNING", "warning", "⚠", "Warning"},
		{"CAUTION", "caution", "⊘", "Caution"},
	}
	for _, k := range kinds {
		repo := contentRepo(map[string]string{
			"posts/x.md":     "---\ntitle: X\ndate: 2026-01-01\n---\n> [!" + k.marker + "]\n> Mind the *gap*.\n",
			"pages/about.md": "---\ntitle: About\n---\n> [!" + k.marker + "]\n> Mind the *gap*.\n",
		})

		site := build(t, repo, now, service.BuildOptions{})

		assertNoProblems(t, site)
		for _, name := range []string{"posts/x/index.html", "about/index.html"} {
			assertContains(t, name, page(t, site, name), alertHTML(k.class, k.glyph, k.title)+
				"<p>Mind the <em>gap</em>.</p>\n</div>")
		}
	}
}

// alertHTML is the opening of an Alert of kind, up to the end of its title.
func alertHTML(kind, glyph, title string) string {
	return `<div class="markdown-alert markdown-alert-` + kind + `">` + "\n" +
		`<p class="markdown-alert-title">` + "\n" +
		`<span class="markdown-alert-icon" aria-hidden="true">` + glyph + "</span>\n" +
		title + "\n</p>\n"
}

func TestAnAlertsMarkerWorksRegardlessOfCase(t *testing.T) {
	repo := contentRepo(map[string]string{
		"posts/x.md": "---\ntitle: X\ndate: 2026-01-01\n---\n> [!note]\n> Lower.\n\n> [!Tip]\n> Mixed.\n",
	})

	site := build(t, repo, now, service.BuildOptions{})

	assertNoProblems(t, site)
	body := page(t, site, "posts/x/index.html")
	assertContains(t, "post", body, alertHTML("note", "◉", "Note")+"<p>Lower.</p>\n</div>")
	assertContains(t, "post", body, alertHTML("tip", "➜", "Tip")+"<p>Mixed.</p>\n</div>")
}

func TestAnAlertCanHaveItsOwnTitleWhichIsEscaped(t *testing.T) {
	repo := contentRepo(map[string]string{
		"posts/x.md": "---\ntitle: X\ndate: 2026-01-01\n---\n" +
			"> [!WARNING] Fish & \"chips\" <3\n> Hot.\n",
	})

	site := build(t, repo, now, service.BuildOptions{})

	assertNoProblems(t, site)
	assertContains(t, "post", page(t, site, "posts/x/index.html"),
		alertHTML("warning", "⚠", "Fish &amp; &quot;chips&quot; &lt;3")+"<p>Hot.</p>\n</div>")
}

func TestNearMissAndNestedAlertMarkersStayBlockquotesWithoutAWarning(t *testing.T) {
	repo := contentRepo(map[string]string{
		"posts/x.md": "---\ntitle: X\ndate: 2026-01-01\n---\n" +
			"> [!WARN]\n> Near miss.\n\n" +
			"- > [!NOTE]\n  > In a list.\n\n" +
			"> > [!TIP]\n> > In a blockquote.\n",
	})

	site := build(t, repo, now, service.BuildOptions{})

	assertNoProblems(t, site)
	body := page(t, site, "posts/x/index.html")
	assertContains(t, "post", body, "<blockquote>\n<p>[!WARN]\nNear miss.</p>\n</blockquote>")
	assertContains(t, "post", body, "<li>\n<blockquote>\n<p>[!NOTE]\nIn a list.</p>\n</blockquote>\n</li>")
	assertContains(t, "post", body,
		"<blockquote>\n<blockquote>\n<p>[!TIP]\nIn a blockquote.</p>\n</blockquote>\n</blockquote>")
	if strings.Contains(body, "markdown-alert") {
		t.Errorf("post has an Alert, want none:\n%s", body)
	}
}

func TestFeedContentHasAPostsAlertsWithTheirGlyphsAndTitles(t *testing.T) {
	repo := contentRepo(map[string]string{
		"site.yaml":  "title: Blog\nauthor: A\nurl: https://blog.example.com/\n",
		"posts/x.md": "---\ntitle: X\ndate: 2026-01-01\n---\n> [!CAUTION] Mind your step\n> Wet floor.\n",
	})

	site := build(t, repo, now, service.BuildOptions{})

	assertNoProblems(t, site)
	f := feed(t, site)
	if len(f.Entries) != 1 {
		t.Fatalf("feed has %d entries, want 1", len(f.Entries))
	}
	want := alertHTML("caution", "⊘", "Mind your step") + "<p>Wet floor.</p>\n</div>"
	if got := f.Entries[0].Content.Text; got != want {
		t.Errorf("feed content = %q, want %q", got, want)
	}
}
