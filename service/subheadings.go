package service

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

// subheadings is the goldmark extension that gives every Subheading an id:
// goldmark's auto ID, or the author's own from "## Heading {#id}". With
// anchors, each Subheading also renders a "#" link to itself, so a reader
// can take its Subheading Link.
type subheadings struct {
	anchors bool
}

// Extend adds the Subheading IDs, and the anchors if x has them, to m.
func (x subheadings) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithAutoHeadingID(), parser.WithAttribute())
	if x.anchors {
		anchored := util.Prioritized(anchoredHeadings{}, 100) //nolint:mnd // goldmark priority
		m.Renderer().AddOptions(renderer.WithNodeRenderers(anchored))
	}
}

// anchoredHeadings renders headings as goldmark does, plus a "#" link to the
// heading's id just before it closes.
type anchoredHeadings struct{}

// RegisterFuncs renders headings with renderHeading.
func (anchoredHeadings) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindHeading, renderHeading)
}

// renderHeading renders the heading node, with its anchor if it has an id.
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
		_, _ = w.WriteString(`<a class="anchor" href="#`)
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
// "Why `go`?".
func plainText(n ast.Node, source []byte) []byte {
	var text bytes.Buffer
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch c := c.(type) {
		case *ast.Text:
			text.Write(c.Segment.Value(source))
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
