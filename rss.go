package main

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	// TODO: Implementer:
	// 1. Opprett request med context
	contextRequest, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	// 2. Sett User-Agent header
	contextRequest.Header.Set("User-Agent", "Gator")
	// 3. Kjør request
	response, err := http.DefaultClient.Do(contextRequest)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	// 4. Les response body
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	// 5. Unmarshal XML til RSSFeed
	var feed RSSFeed
	err = xml.Unmarshal(body, &feed)
	if err != nil {
		return nil, err
	}
	// 6. Unescape HTML entities
	feed.unescapeFeed()
	// 7. Return feed
	return &feed, nil
}

// unescapeFeed kjører html.UnescapeString på alle tekstfelt
func (feed *RSSFeed) unescapeFeed() {
	// TODO: Unescape:
	// - feed.Channel.Title
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	// - feed.Channel.Description
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	// - Hver item.Title
	for i := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
	}
	// - Hver item.Description
	for i := range feed.Channel.Item {
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
	}
}
