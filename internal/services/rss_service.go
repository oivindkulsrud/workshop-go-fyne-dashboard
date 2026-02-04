package services

import (
	"fmt"
	"time"

	"github.com/mmcdole/gofeed"
)

// RSSItem represents a single RSS feed item
type RSSItem struct {
	Title   string
	Link    string
	PubDate time.Time
}

// RSSService handles fetching RSS feeds
type RSSService struct {
	feedURL string
	parser  *gofeed.Parser
}

// NewRSSService creates a new RSS service
func NewRSSService(feedURL string) *RSSService {
	return &RSSService{
		feedURL: feedURL,
		parser:  gofeed.NewParser(),
	}
}

// FetchFeed fetches and parses the RSS feed
func (s *RSSService) FetchFeed() ([]RSSItem, error) {
	feed, err := s.parser.ParseURL(s.feedURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch RSS feed: %w", err)
	}

	if feed == nil || len(feed.Items) == 0 {
		return nil, fmt.Errorf("no items in RSS feed")
	}

	// Limit to 20 most recent items
	limit := 20
	if len(feed.Items) < limit {
		limit = len(feed.Items)
	}

	items := make([]RSSItem, 0, limit)
	for i := 0; i < limit; i++ {
		item := feed.Items[i]

		pubDate := time.Time{}
		if item.PublishedParsed != nil {
			pubDate = *item.PublishedParsed
		}

		items = append(items, RSSItem{
			Title:   item.Title,
			Link:    item.Link,
			PubDate: pubDate,
		})
	}

	return items, nil
}
