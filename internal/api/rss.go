package api

import (
	"encoding/xml"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/juani/nextjs-go-blog/internal/store"
)

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	Language      string    `xml:"language"`
	LastBuildDate string    `xml:"lastBuildDate"`
	Items         []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
}

// RSS handles GET /rss.xml.
func RSS(s *Server, w http.ResponseWriter, r *http.Request) {
	posts, _, err := s.Store.ListPosts(r.Context(), store.ListParams{
		Limit: 50,
	})
	if err != nil {
		slog.Error("go route rss query", "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	base := strings.TrimRight(s.SiteURL, "/")
	items := make([]rssItem, 0, len(posts))
	for _, post := range posts {
		link := base + "/posts/" + post.Slug
		items = append(items, rssItem{
			Title:       post.Title,
			Link:        link,
			GUID:        link,
			PubDate:     post.CreatedAt.Format(time.RFC1123Z),
			Description: post.Excerpt,
		})
	}

	feed := rssFeed{
		Version: "2.0",
		Channel: rssChannel{
			Title:         "Next.js + Go Blog",
			Link:          base,
			Description:   "Un blog sobre Next.js 16.5, Go Route Handlers y SQLite pure-Go.",
			Language:      "es",
			LastBuildDate: time.Now().UTC().Format(time.RFC1123Z),
			Items:         items,
		},
	}

	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(xml.Header)); err != nil {
		return
	}
	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")
	if err := encoder.Encode(feed); err != nil {
		slog.Error("go route rss encode", "err", err)
	}
}
