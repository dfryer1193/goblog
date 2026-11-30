package service

import (
	alert "github.com/yuin/goldmark-alert"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

// alertParser turns each top-level blockquote marked as an Alert, such as
// "> [!NOTE]", into an Alert. A marker of any case works; anything else,
// such as "> [!WARN]" or a marker in a list, stays a blockquote, and isn't a
// Warning.
func alertParser() parser.Extension {
	return alert.NewParser(alert.WithAllowsNested(false))
}

// alertRenderer renders Alerts with their titles, each after its kind's
// glyph in place of goldmark-alert's octicons. The glyph is hidden from
// screen readers, which read the title instead; the stylesheet colours it
// like the title. goldmark-alert matches kinds to glyphs regardless of case.
func alertRenderer() html.Extension {
	glyph := func(g string) string {
		return `<span class="markdown-alert-icon" aria-hidden="true">` + g + `</span>`
	}
	return alert.NewHTMLRenderer(alert.WithAlertIcons(map[string]string{
		"NOTE":      glyph("◉"),
		"TIP":       glyph("➜"),
		"IMPORTANT": glyph("‼"),
		"WARNING":   glyph("⚠"),
		"CAUTION":   glyph("⊘"),
	}))
}
