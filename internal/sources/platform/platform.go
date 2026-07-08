package platform

import "strings"

func Detect(link string) string {
	link = strings.ToLower(link)
	platforms := map[string]string{
		"linkedin.com":  "linkedin",
		"twitter.com":   "twitter",
		"x.com":         "twitter",
		"facebook.com":  "facebook",
		"instagram.com": "instagram",
		"github.com":    "github",
		"gitlab.com":    "gitlab",
		"medium.com":    "blog",
		"kompas.com":    "news",
		"detik.com":     "news",
		"tribunnews":    "news",
		"tempo.co":      "news",
		"cnbcindonesia": "news",
		"antaranews":    "news",
		"reddit.com":    "reddit",
		"t.me":          "telegram",
		"telegram":      "telegram",
		"pinterest.com": "social",
		"flickr.com":    "photo",
		"wordpress.com": "blog",
		"wikipedia.org": "wiki",
	}
	for domain, p := range platforms {
		if strings.Contains(link, domain) {
			return p
		}
	}
	return "web"
}