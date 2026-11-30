package service_test

import (
	"slices"
	"testing"

	"github.com/dfryer1193/goblog/service"
)

func TestSubheadingsHaveIDsAndALinkToThemselves(t *testing.T) {
	repo := contentRepo(map[string]string{
		"posts/x.md": "---\ntitle: X\ndate: 2026-01-01\n---\n" +
			"## Getting Started\n\nWords.\n\n### Why `go`?\n\nMore.\n",
	})

	site := build(t, repo, now, service.BuildOptions{})

	assertNoProblems(t, site)
	body := page(t, site, "posts/x/index.html")
	assertContains(t, "post", body, `<h2 id="getting-started">Getting Started`+
		`<a class="self-link" href="#getting-started" aria-label="Link to Getting Started">#</a></h2>`)
	assertContains(t, "post", body, `<h3 id="why-go">Why <code>go</code>?`+
		`<a class="self-link" href="#why-go" aria-label="Link to Why go?">#</a></h3>`)
}

func TestASubheadingsLinkIsLabelledWithTheTextItShows(t *testing.T) {
	repo := contentRepo(map[string]string{
		"posts/x.md": "---\ntitle: X\ndate: 2026-01-01\n---\n" +
			"## A &amp; B \\* &#35;1 \"q\" `a \\* b` *em*\n",
	})

	site := build(t, repo, now, service.BuildOptions{})

	assertNoProblems(t, site)
	assertContains(t, "post", page(t, site, "posts/x/index.html"),
		`aria-label="Link to A &amp; B * #1 &quot;q&quot; a \* b em">#</a></h2>`)
}

// Shared Subheading Links depend on these IDs staying the same across goldmark
// upgrades (ADR-0003): a link's URL is part of its heading's ID, and letters
// outside ASCII are dropped.
func TestSubheadingIDsKeepGoldmarksSpelling(t *testing.T) {
	repo := contentRepo(map[string]string{
		"posts/x.md": "---\ntitle: X\ndate: 2026-01-01\n---\n" +
			"## See [docs](https://example.com/y)\n\n## Café & crème\n",
	})

	site := build(t, repo, now, service.BuildOptions{})

	assertNoProblems(t, site)
	body := page(t, site, "posts/x/index.html")
	assertContains(t, "post", body, `<h2 id="see-docshttpsexamplecomy">`)
	assertContains(t, "post", body, `<h2 id="caf--crme">`)
}

func TestSubheadingIDsCanBePinnedAndRepeatsAreNumberedOnPostsAndPages(t *testing.T) {
	headings := "## Setup\n\n## Setup\n\n## Renamed Heading {#install}\n\n## ¡¿!\n"
	repo := contentRepo(map[string]string{
		"posts/x.md":     "---\ntitle: X\ndate: 2026-01-01\n---\n" + headings,
		"pages/about.md": "---\ntitle: About\n---\n" + headings,
	})

	site := build(t, repo, now, service.BuildOptions{})

	assertNoProblems(t, site)
	for _, name := range []string{"posts/x/index.html", "about/index.html"} {
		assertInOrder(
			t,
			name,
			page(t, site, name),
			`<h2 id="setup">Setup<a class="self-link" href="#setup"`,
			`<h2 id="setup-1">Setup<a class="self-link" href="#setup-1"`,
			`<h2 id="install">Renamed Heading<a class="self-link" href="#install" aria-label="Link to Renamed Heading">`,
			`<h2 id="heading">¡¿!<a class="self-link" href="#heading"`,
		)
	}
}

func TestLinksToAMissingSubheadingStayLinksWithAWarning(t *testing.T) {
	repo := contentRepo(map[string]string{
		"posts/x.md": "---\ntitle: X\ndate: 2026-01-01\n---\n" +
			"## Here\n\n" +
			"[ok](#here), [nope](#nope), [other ok](other.md#there), [other nope](other.md#gone), " +
			"[about ok](../pages/about.md#me), [about nope](../pages/about.md#you) and [top](other.md).\n",
		"posts/other.md": "---\ntitle: Other\ndate: 2026-01-01\n---\n## There\n",
		"pages/about.md": "---\ntitle: About\n---\n## Me {#me}\n",
	})

	site := build(t, repo, now, service.BuildOptions{})

	assertNoProblems(t, site)
	body := page(t, site, "posts/x/index.html")
	assertContains(t, "post", body, `<a href="#nope">nope</a>`)
	assertContains(t, "post", body, `<a href="/posts/other/#gone">other nope</a>`)
	assertContains(t, "post", body, `<a href="/about/#you">about nope</a>`)
	want := []string{
		`posts/x.md: link "#nope" points at a Subheading posts/x.md doesn't have`,
		`posts/x.md: link "other.md#gone" points at a Subheading posts/other.md doesn't have`,
		`posts/x.md: link "../pages/about.md#you" points at a Subheading pages/about.md doesn't have`,
	}
	if got := warningStrings(site); !slices.Equal(got, want) {
		t.Errorf("got warnings %q, want %q", got, want)
	}
}

func TestSubheadingIDsUsedTwiceRenderWithAWarning(t *testing.T) {
	repo := contentRepo(map[string]string{
		"posts/x.md": "---\ntitle: X\ndate: 2026-01-01\n---\n" +
			"## One {#same}\n\n## Two {#same}\n\n## Auto\n\n## Pinned {#auto}\n\n## Fine\n",
	})

	site := build(t, repo, now, service.BuildOptions{})

	assertNoProblems(t, site)
	body := page(t, site, "posts/x/index.html")
	assertInOrder(t, "post", body,
		`<h2 id="same">One`, `<h2 id="same">Two`, `<h2 id="auto">Auto`, `<h2 id="auto">Pinned`)
	want := []string{
		`posts/x.md: Subheading ID "auto" is used 2 times, so its Subheading Links go to the first`,
		`posts/x.md: Subheading ID "same" is used 2 times, so its Subheading Links go to the first`,
	}
	if got := warningStrings(site); !slices.Equal(got, want) {
		t.Errorf("got warnings %q, want %q", got, want)
	}
}

func TestFeedContentKeepsSubheadingIDsButNotTheirLinks(t *testing.T) {
	repo := contentRepo(map[string]string{
		"posts/x.md": "---\ntitle: X\ndate: 2026-01-01\n---\n## Setup\n\nSee [setup](#setup).\n",
	})

	site := build(t, repo, now, service.BuildOptions{})

	assertNoProblems(t, site)
	content := feed(t, site).Entries[0].Content.Text
	assertContains(t, "X's feed content", content, `<h2 id="setup">Setup</h2>`)
	assertContains(t, "X's feed content", content, `<a href="https://blog.example.com/posts/x/#setup">setup</a>`)
	// The Post's own page keeps its self-links and in-page links.
	post := page(t, site, "posts/x/index.html")
	assertContains(t, "post", post, `<a class="self-link" href="#setup"`)
	assertContains(t, "post", post, `<a href="#setup">setup</a>`)
}
