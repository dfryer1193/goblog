package service

import (
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/dfryer1193/goblog/models"
)

// findFavicon makes every page link to the favicon site.yaml names, if it
// names one, instead of goblog's own. The favicon is one of the Content
// Repository's images, so copyImages must run first. One that isn't there is
// a Warning, and the site keeps goblog's own.
//
// The link carries a hash of the favicon's contents, because images are
// cached for a day under names that don't change when the author replaces them.
func findFavicon(b *siteBuild) error {
	if b.settings.Favicon == "" {
		return nil
	}
	name := path.Clean(b.settings.Favicon)
	warn := func(why string) {
		b.warnings = append(b.warnings, models.Warning{
			Path:    settingsFile,
			Message: fmt.Sprintf("favicon %q %s, so the site uses the default favicon", b.settings.Favicon, why),
		})
	}
	if !strings.HasPrefix(name, imagesDir+"/") {
		warn("isn't a path in " + imagesDir + "/")
		return nil
	}
	data, ok := b.out.files[name]
	if !ok {
		warn("is not found")
		return nil
	}
	b.out.favicon = (&url.URL{Path: "/" + name, RawQuery: "v=" + contentHash(data)}).String()
	return nil
}
