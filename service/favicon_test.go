package service_test

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/dfryer1193/goblog/models"
	"github.com/dfryer1193/goblog/service"
)

// faviconLink matches a page's favicon link, capturing its URL.
var faviconLink = regexp.MustCompile(`<link rel="icon" href="([^"]+)">`)

func TestEveryPageLinksToTheFaviconWithAVersionThatFollowsItsContents(t *testing.T) {
	faviconURL := func(contents string) string {
		site := build(t, contentRepo(map[string]string{
			"site.yaml":               testSettings + "favicon: ./images/site/my icon.svg\n",
			"images/site/my icon.svg": contents,
			"posts/x.md":              "---\ntitle: X\ndate: 2026-01-01\ntags: [go]\n---\n",
			"pages/about.md":          "---\ntitle: About\n---\n",
		}), now, service.BuildOptions{})
		assertNoProblems(t, site)
		if len(site.Warnings) != 0 {
			t.Errorf("got warnings %v, want none", site.Warnings)
		}
		if got := page(t, site, "images/site/my icon.svg"); got != contents {
			t.Errorf("favicon = %q, want it copied unchanged as %q", got, contents)
		}
		var link string
		for _, name := range site.Paths() {
			if !strings.HasSuffix(name, ".html") {
				continue
			}
			m := faviconLink.FindStringSubmatch(page(t, site, name))
			if m == nil {
				t.Fatalf("%s links no favicon", name)
			}
			if link != "" && m[1] != link {
				t.Errorf("%s links favicon %s, want %s as on other pages", name, m[1], link)
			}
			link = m[1]
		}
		return link
	}

	first, second := faviconURL("<svg>1</svg>"), faviconURL("<svg>2</svg>")

	if want := regexp.MustCompile(`^/images/site/my%20icon\.svg\?v=[0-9a-f]{10}$`); !want.MatchString(first) {
		t.Errorf("favicon URL = %q, want it to match %s", first, want)
	}
	if first == second {
		t.Errorf("favicon URL is %q for two different favicons", first)
	}
}

// assertDefaultFavicon checks that the index links to goblog's own favicon,
// and that it's on the site.
func assertDefaultFavicon(t *testing.T, site *models.Site) {
	t.Helper()
	m := faviconLink.FindStringSubmatch(page(t, site, "index.html"))
	if m == nil || !strings.HasPrefix(m[1], "/assets/favicon.") {
		t.Fatalf("index has favicon link %q, want goblog's own favicon", m)
	}
	icon := page(t, site, strings.TrimPrefix(m[1], "/"))
	assertContains(t, "default favicon", icon, "<svg")
	// The Go gopher's licence requires crediting its designer.
	assertContains(t, "default favicon", icon, "Renee French")
}

func TestWithoutAFaviconSettingTheSiteUsesTheDefault(t *testing.T) {
	site := build(t, contentRepo(map[string]string{"images/favicon.svg": "<svg/>"}), now, service.BuildOptions{})

	assertDefaultFavicon(t, site)
}

func TestAFaviconThatIsntAnImageOnTheSiteFallsBackToTheDefaultWithAWarning(t *testing.T) {
	tests := []struct {
		name    string
		favicon string
		want    string
	}{
		{"missing", "images/nope.svg", "is not found"},
		{"a folder", "images/site", "is not found"},
		{"a symlink", "images/link.svg", "is not found"},
		{"outside images/", "favicon.svg", "isn't a path in images/"},
		{"escaping images/", "images/../favicon.svg", "isn't a path in images/"},
		{"a URL", "https://example.com/favicon.svg", "isn't a path in images/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := contentRepo(map[string]string{
				"site.yaml":            testSettings + "favicon: " + tt.favicon + "\n",
				"favicon.svg":          "<svg/>",
				"images/site/icon.svg": "<svg/>",
			})
			repo["images/link.svg"] = &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte("../favicon.svg")}

			site := build(t, repo, now, service.BuildOptions{})

			assertNoProblems(t, site)
			if ws := warningStrings(site); len(ws) != 1 || !strings.HasPrefix(ws[0], "site.yaml: ") ||
				!strings.Contains(ws[0], `"`+tt.favicon+`" `+tt.want) {
				t.Errorf("got warnings %q, want one about site.yaml saying %q %s", ws, tt.favicon, tt.want)
			}
			assertDefaultFavicon(t, site)
		})
	}
}
