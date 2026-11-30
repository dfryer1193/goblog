package service

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/util"

	"github.com/dfryer1193/goblog/models"
)

// selfLinks says whether Subheadings render their self-link: a "#" link to
// the Subheading itself, so a reader can take its Subheading Link.
type selfLinks bool

const (
	// withSelfLinks is for the site's pages.
	withSelfLinks selfLinks = true
	// withoutSelfLinks is for the feed: feed readers don't load the
	// stylesheet that hides self-links until they're wanted.
	withoutSelfLinks selfLinks = false
)

// subheadingIDOptions are the parser options that give every Subheading an
// id: goldmark's auto ID, or the author's own from "## Heading {#id}". They
// go to parser.New itself, not through an extension: goldmark sets up its
// heading parsers before it reads extensions' options.
func subheadingIDOptions() []parser.Option {
	return []parser.Option{parser.WithAutoHeadingID(), parser.WithAttribute()}
}

// selfLinkedHeadings is the HTML renderer extension that renders headings as
// goldmark does, plus the Subheading's self-link just before it closes.
type selfLinkedHeadings struct{}

// RendererOptions renders headings with renderHeading.
func (selfLinkedHeadings) RendererOptions(*html.Config) []html.Option {
	return []html.Option{html.WithNodeRenderer(ast.KindHeading, html.NodeRendererFunc(renderHeading))}
}

// renderHeading renders the heading node, with its self-link if it has an
// id. It's only registered for headings, so node is always an *ast.Heading,
// and only with the HTML renderer, which always writes to a util.BufWriter.
func renderHeading(
	writer io.Writer, source []byte, node ast.Node, entering bool, rc renderer.Context,
) (ast.WalkStatus, error) {
	w, _ := writer.(util.BufWriter)
	n, _ := node.(*ast.Heading)
	level := "0123456"[n.Level]
	if entering {
		_, _ = w.WriteString("<h")
		_ = w.WriteByte(level)
		if n.Attributes() != nil {
			html.RenderAttributes(w, source, n, html.HeadingAttributeFilter, rc)
		}
		_ = w.WriteByte('>')
		return ast.WalkContinue, nil
	}
	if id, ok := headingID(n, source); ok {
		_, _ = w.WriteString(`<a class="self-link" href="#`)
		_, _ = html.ContextLinkURLWriter(rc).WriteString(id)
		_, _ = w.WriteString(`" aria-label="Link to `)
		_, _ = html.ContextTextWriter(rc).Write(plainText(n, source))
		_, _ = w.WriteString(`">#</a>`)
	}
	_, _ = w.WriteString("</h")
	_ = w.WriteByte(level)
	_, _ = w.WriteString(">\n")
	return ast.WalkContinue, nil
}

// headingID returns the heading n's id, if it has one. source is the
// Markdown n was parsed from.
func headingID(n *ast.Heading, source []byte) (string, bool) {
	v, ok := n.Attribute("id")
	if !ok {
		return "", false
	}
	id := v.Value(source)
	return id, id != ""
}

// plainText is the text n shows, without its markup: e.g. "Why go?" for
// "Why `go`?". Like goldmark's renderer, it resolves backslash escapes and
// character references, except in code spans.
func plainText(n ast.Node, source []byte) []byte {
	var text bytes.Buffer
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch c := c.(type) {
		case *ast.Text:
			text.WriteString(c.Value.Value(source))
			if c.SoftLineBreak() || c.HardLineBreak() {
				text.WriteByte(' ')
			}
		case *ast.CodeSpan:
			text.WriteString(c.Value.Value(source))
		}
		return ast.WalkContinue, nil
	})
	return bytes.TrimSpace(text.Bytes())
}

// subheadingIDs counts how many of the Subheadings in doc, parsed from
// source, have each id.
func subheadingIDs(doc ast.Node, source []byte) map[string]int {
	ids := map[string]int{}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, isHeading := n.(*ast.Heading)
		if !isHeading || !entering {
			return ast.WalkContinue, nil
		}
		if id, ok := headingID(h, source); ok {
			ids[id]++
		}
		return ast.WalkContinue, nil
	})
	return ids
}

// warnRepeatedSubheadingIDs returns a Warning, as from the Content Repository
// file name, for each id that more than one of d's Subheadings has, sorted
// by id. goldmark numbers repeated auto IDs, so only an author's own
// "{#id}" can repeat one.
func (d *document) warnRepeatedSubheadingIDs(name string) []models.Warning {
	var warnings []models.Warning
	for _, id := range slices.Sorted(maps.Keys(d.ids)) {
		n := d.ids[id]
		if n <= 1 {
			continue
		}
		warnings = append(warnings, models.Warning{
			Path:    name,
			Message: fmt.Sprintf("Subheading ID %q is used %d times, so its Subheading Links go to the first", id, n),
		})
	}
	return warnings
}

// warnMissingSubheadings returns a Warning, as from the Content Repository file
// name, for each of d's links to a Subheading that the Post or Page it
// points at doesn't have. Links to a Post or Page that isn't onSite are
// left out: they're plain text already. docs are the parsed Posts and Pages.
func (d *document) warnMissingSubheadings(
	name string,
	onSite map[string]bool,
	docs map[string]*document,
) []models.Warning {
	var warnings []models.Warning
	for _, l := range d.subheadingLinks {
		target, ok := docs[l.target]
		if !onSite[l.target] || !ok || target.ids[l.id] > 0 {
			continue
		}
		warnings = append(warnings, models.Warning{
			Path:    name,
			Message: fmt.Sprintf("link %q points at a Subheading %s doesn't have", l.dest, l.target),
		})
	}
	return warnings
}
