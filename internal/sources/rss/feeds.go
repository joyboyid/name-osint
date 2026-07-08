package rss

type Feed struct {
	Name string
	URL  string
}

func DefaultFeeds() []Feed {
	return []Feed{
		{Name: "kompas", URL: "https://rss.kompas.com/"},
		{Name: "detik", URL: "https://rss.detik.com/index.php/detikcom_all"},
		{Name: "cnnindonesia", URL: "https://www.cnnindonesia.com/rss"},
		{Name: "tribunnews", URL: "https://www.tribunnews.com/rss"},
		{Name: "tempo", URL: "https://rss.tempo.co/nasional"},
		{Name: "antaranews", URL: "https://www.antaranews.com/rss/nasional.xml"},
	}
}