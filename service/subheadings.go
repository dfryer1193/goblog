package service

import (
	"bytes"
	"fmt"
	"maps"
	"slices"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"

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

// subheadings is the goldmark extension that gives every Subheading an id:
// goldmark's auto ID, or the author's own from "## Heading {#id}", and, with
// selfLinks, a self-link.
type subheadings struct {
	selfLinks selfLinks
}

// Extend adds the Subheading IDs, and the self-links if x has them, to m.
func (x subheadings) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithAutoHeadingID(), parser.WithAttribute())
	if x.selfLinks {
		selfLinked := util.Prioritized(selfLinkedHeadings{}, 100) //nolint:mnd // goldmark priority
		m.Renderer().AddOptions(renderer.WithNodeRenderers(selfLinked))
	}
}

// selfLinkedHeadings renders headings as goldmark does, plus the
// Subheading's self-link just before it closes.
type selfLinkedHeadings struct{}

// RegisterFuncs renders headings with renderHeading.
func (selfLinkedHeadings) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindHeading, renderHeading)
}

// renderHeading renders the heading node, with its self-link if it has an
// id. It's only registered for headings, so node is always an *ast.Heading.
func renderHeading(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	n, _ := node.(*ast.Heading)
	level := "0123456"[n.Level]
	if entering {
		_, _ = w.WriteString("<h")
		_ = w.WriteByte(level)
		if n.Attributes() != nil {
			html.RenderAttributes(w, n, html.HeadingAttributeFilter)
		}
		_ = w.WriteByte('>')
		return ast.WalkContinue, nil
	}
	if id, ok := headingID(n); ok {
		_, _ = w.WriteString(`<a class="self-link" href="#`)
		_, _ = w.Write(util.EscapeHTML(util.URLEscape(id, false)))
		_, _ = w.WriteString(`" aria-label="Link to `)
		_, _ = w.Write(util.EscapeHTML(plainText(n, source)))
		_, _ = w.WriteString(`">#</a>`)
	}
	_, _ = w.WriteString("</h")
	_ = w.WriteByte(level)
	_, _ = w.WriteString(">\n")
	return ast.WalkContinue, nil
}

// headingID returns the heading n's id, if it has one.
func headingID(n *ast.Heading) ([]byte, bool) {
	v, ok := n.AttributeString("id")
	if !ok {
		return nil, false
	}
	id, ok := v.([]byte)
	return id, ok && len(id) > 0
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
			v := c.Segment.Value(source)
			if !c.IsRaw() {
				v = util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(v)))
			}
			text.Write(v)
			if c.SoftLineBreak() || c.HardLineBreak() {
				text.WriteByte(' ')
			}
		case *ast.String:
			text.Write(c.Value)
		}
		return ast.WalkContinue, nil
	})
	return bytes.TrimSpace(text.Bytes())
}

// subheadingIDs counts how many of the Subheadings in doc have each id.
func subheadingIDs(doc ast.Node) map[string]int {
	ids := map[string]int{}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, isHeading := n.(*ast.Heading)
		if !isHeading || !entering {
			return ast.WalkContinue, nil
		}
		if id, ok := headingID(h); ok {
			ids[string(id)]++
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
