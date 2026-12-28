package service

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"  // decode GIF sizes for og:image:width and height
	_ "image/jpeg" // decode JPEG sizes for og:image:width and height
	_ "image/png"  // decode PNG sizes for og:image:width and height
	"net/url"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/dfryer1193/goblog/models"
)

// Link Previews are the cards that sites such as LinkedIn, Mastodon, Slack
// and Discord show for a link to the site. They come from each page's
// description and its Open Graph tags (https://ogp.me), which only a site
// with a base URL has, because their URLs must be absolute.

// descriptionLength is the most characters a page's description has before
// it's cut at a word, about what search results and Link Previews show.
const descriptionLength = 200

// previewImageTypes are the image formats Link Previews show, by extension.
// SVG isn't one: no major site renders an SVG preview image.
var previewImageTypes = map[string]bool{ //nolint:gochecknoglobals // fixed set
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
}

// previewImage is a Link Preview's image.
type previewImage struct {
	// URL is the image's absolute URL, versioned by its contents.
	URL string
	// Width and Height are its size in pixels, or 0 if goblog can't read
	// it (WebP).
	Width, Height int
}

// describe makes a page description from text: its whitespace collapsed, and
// cut at the last word that fits in descriptionLength characters, with an
// ellipsis, if it's longer.
func describe(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) <= descriptionLength {
		return text
	}
	runes := []rune(text)
	cut := string(runes[:descriptionLength])
	if i := strings.LastIndexByte(cut, ' '); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,;:.-—") + "…"
}

// findSiteImage finds the Link Preview image site.yaml names, if it names
// one, for every page that has none of its own. It's one of the Content
// Repository's images, so copyImages must run first.
func findSiteImage(b *siteBuild) error {
	if b.settings.Image != "" {
		b.out.image = b.previewImage(settingsFile, b.settings.Image)
	}
	return nil
}

// previewImage finds the Link Preview image name, which the file source
// names, among the site's images. One that isn't there, or isn't in a format
// Link Previews show, is a Warning, and gives nil.
func (b *siteBuild) previewImage(source, name string) *previewImage {
	warn := func(why string) *previewImage {
		b.warnings = append(b.warnings, models.Warning{
			Path:    source,
			Message: fmt.Sprintf("image %q %s, so Link Previews leave it out", name, why),
		})
		return nil
	}
	if !hasFeed(&b.settings) {
		return nil // no base URL, so no Open Graph tags to put it in
	}
	clean := path.Clean(name)
	if !strings.HasPrefix(clean, imagesDir+"/") {
		return warn("isn't a path in " + imagesDir + "/")
	}
	if !previewImageTypes[strings.ToLower(path.Ext(clean))] {
		return warn("isn't a PNG, JPEG, GIF or WebP image")
	}
	data, ok := b.out.files[clean]
	if !ok {
		return warn("is not found")
	}
	u := b.settings.URL + (&url.URL{Path: "/" + clean, RawQuery: "v=" + contentHash(data)}).String()
	img := &previewImage{URL: u}
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		img.Width, img.Height = cfg.Width, cfg.Height
	}
	return img
}
