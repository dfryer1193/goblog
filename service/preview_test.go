package service_test

import (
	"bytes"
	"image"
	"image/png"
	"regexp"
	"strings"
	"testing"

	"github.com/dfryer1193/goblog/service"
)

// meta returns the content of the page's <meta> with the given property or
// name, or "" if it has none.
func meta(t *testing.T, html, key string) string {
	t.Helper()
	re := regexp.MustCompile(`<meta (?:property|name)="` + regexp.QuoteMeta(key) + `" content="([^"]*)">`)
	m := re.FindStringSubmatch(html)
	if m == nil {
		return ""
	}
	return m[1]
}

// pngOf returns a w×h PNG.
func pngOf(t *testing.T, w, h int) string {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestAPostPageHasALinkPreviewOfItsTitleSummaryAndPublishDate(t *testing.T) {
	site := build(t, contentRepo(map[string]string{
		"site.yaml": testSettings + "author: A. Writer\ndescription: Site things\n",
		"posts/on agile.md": "---\ntitle: On \"Agile\"\ndate: 2026-01-02\ntags: [agile, scrum]\n" +
			"summary: Scrum by default slows teams down.\n---\n\nFirst paragraph.\n",
	}), now, service.BuildOptions{})
	assertNoProblems(t, site)
	html := page(t, site, "posts/on agile/index.html")

	for key, want := range map[string]string{
		"description":            "Scrum by default slows teams down.",
		"og:type":                "article",
		"og:title":               "On &#34;Agile&#34;",
		"og:description":         "Scrum by default slows teams down.",
		"og:url":                 "https://blog.example.com/posts/on%20agile/",
		"og:site_name":           "Test blog",
		"twitter:card":           "summary",
		"article:published_time": "2026-01-02T00:00:00Z",
		"article:author":         "A. Writer",
	} {
		if got := meta(t, html, key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	assertContains(t, "post page", html, `<link rel="canonical" href="https://blog.example.com/posts/on%20agile/">`)
	assertInOrder(t, "post page", html,
		`<meta property="article:tag" content="agile">`, `<meta property="article:tag" content="scrum">`)
	if got := meta(t, html, "og:image"); got != "" {
		t.Errorf("og:image = %q, want none without an image", got)
	}
}

func TestAPostWithoutASummaryIsDescribedByItsFirstParagraphCutAtAWord(t *testing.T) {
	long := strings.Repeat("word ", 60) // 300 characters
	site := build(t, contentRepo(map[string]string{
		"posts/x.md": "---\ntitle: X\ndate: 2026-01-01\n---\n\n" + long + "\n\nSecond.\n",
	}), now, service.BuildOptions{})
	got := meta(t, page(t, site, "posts/x/index.html"), "og:description")

	if !strings.HasSuffix(got, "word…") || len([]rune(got)) > 201 || strings.Contains(got, "Second") {
		t.Errorf("og:description = %q, want the first paragraph cut at a word within 200 characters", got)
	}
}

func TestOtherPagesHaveAWebsiteLinkPreviewOfTheSite(t *testing.T) {
	site := build(t, contentRepo(map[string]string{
		"site.yaml":      testSettings + "description: Site things\n",
		"pages/about.md": "---\ntitle: About\n---\n",
	}), now, service.BuildOptions{})

	for name, wantTitle := range map[string]string{"index.html": "Test blog", "about/index.html": "About"} {
		html := page(t, site, name)
		if got := meta(t, html, "og:type"); got != "website" {
			t.Errorf("%s og:type = %q, want website", name, got)
		}
		if got := meta(t, html, "og:title"); got != wantTitle {
			t.Errorf("%s og:title = %q, want %q", name, got, wantTitle)
		}
		if got := meta(t, html, "og:description"); got != "Site things" {
			t.Errorf("%s og:description = %q, want the site's", name, got)
		}
	}
	if html := page(t, site, "404.html"); strings.Contains(html, "og:") || strings.Contains(html, "canonical") {
		t.Errorf("404 page has a Link Preview or canonical link")
	}
}

func TestAPostsImageOrElseTheSitesIsTheLinkPreviewImage(t *testing.T) {
	site := build(t, contentRepo(map[string]string{
		"site.yaml":          testSettings + "image: images/site.png\n",
		"images/site.png":    pngOf(t, 1200, 630),
		"images/post.png":    pngOf(t, 800, 400),
		"posts/own.md":       "---\ntitle: Own\ndate: 2026-01-01\nimage: images/post.png\n---\n",
		"posts/inherited.md": "---\ntitle: Inherited\ndate: 2026-01-01\n---\n",
	}), now, service.BuildOptions{})
	assertNoProblems(t, site)
	if len(site.Warnings) != 0 {
		t.Errorf("got warnings %v, want none", site.Warnings)
	}

	tests := []struct {
		page, image, width, height string
	}{
		{"posts/own/index.html", "post.png", "800", "400"},
		{"posts/inherited/index.html", "site.png", "1200", "630"},
		{"index.html", "site.png", "1200", "630"},
	}
	for _, tt := range tests {
		html := page(t, site, tt.page)
		want := regexp.MustCompile(
			`^https://blog\.example\.com/images/` + regexp.QuoteMeta(tt.image) + `\?v=[0-9a-f]{10}$`)
		if got := meta(t, html, "og:image"); !want.MatchString(got) {
			t.Errorf("%s og:image = %q, want it to match %s", tt.page, got, want)
		}
		if w, h := meta(t, html, "og:image:width"), meta(t, html, "og:image:height"); w != tt.width || h != tt.height {
			t.Errorf("%s image size = %s×%s, want %s×%s", tt.page, w, h, tt.width, tt.height)
		}
		if got := meta(t, html, "twitter:card"); got != "summary_large_image" {
			t.Errorf("%s twitter:card = %q, want summary_large_image", tt.page, got)
		}
	}
}

func TestALinkPreviewImageThatPreviewsCantShowIsLeftOutWithAWarning(t *testing.T) {
	tests := []struct{ name, image, why string }{
		{"svg", "images/icon.svg", "isn't a PNG, JPEG, GIF or WebP image"},
		{"missing", "images/nope.png", "is not found"},
		{"outside images", "posts/x.png", "isn't a path in images/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			site := build(t, contentRepo(map[string]string{
				"images/icon.svg": "<svg/>",
				"posts/x.md":      "---\ntitle: X\ndate: 2026-01-01\nimage: " + tt.image + "\n---\n",
			}), now, service.BuildOptions{})
			assertNoProblems(t, site)

			if len(site.Warnings) != 1 || site.Warnings[0].Path != "posts/x.md" ||
				!strings.Contains(site.Warnings[0].Message, tt.why) {
				t.Errorf("warnings = %v, want one for posts/x.md saying it %s", site.Warnings, tt.why)
			}
			if got := meta(t, page(t, site, "posts/x/index.html"), "og:image"); got != "" {
				t.Errorf("og:image = %q, want none", got)
			}
		})
	}
}

func TestASiteWithoutABaseURLHasNoLinkPreviews(t *testing.T) {
	repo := contentRepo(map[string]string{"posts/x.md": "---\ntitle: X\ndate: 2026-01-01\n---\n"})
	delete(repo, "site.yaml")
	site := build(t, repo, now, service.BuildOptions{})

	if html := page(t, site, "posts/x/index.html"); strings.Contains(html, "og:") {
		t.Errorf("post page has Open Graph tags without a base URL")
	}
}
