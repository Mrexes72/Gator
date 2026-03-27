package main

import (
	"context"
	"database/sql"
	"fmt"
	"gator/internal/database"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
)

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedsToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't get next feed: %w", err)
	}

	log.Printf("Fetching feed: %s", feed.Name)

	err = s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		LastFetchedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
		UpdatedAt:     time.Now().UTC(),
		ID:            feed.ID,
	})
	if err != nil {
		return fmt.Errorf("couldn't mark feed as fetched: %w", err)
	}

	rssFeed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return fmt.Errorf("couldn't fetch feed: %w", err)
	}

	// ✅ Lagre posts i database
	for _, item := range rssFeed.Channel.Item {
		// Parse published date
		publishedAt, err := parsePublishedDate(item.PubDate)
		if err != nil {
			log.Printf("Warning: couldn't parse date %q for post %q: %v",
				item.PubDate, item.Title, err)
			// Fortsett med NULL published_at
		}

		// Opprett post
		_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Title:       item.Title,
			Url:         item.Link,
			Description: sql.NullString{String: item.Description, Valid: item.Description != ""},
			PublishedAt: publishedAt,
			FeedID:      feed.ID,
		})

		if err != nil {
			// Ignorer duplicate URL errors
			if strings.Contains(err.Error(), "duplicate key") {
				continue
			}
			log.Printf("Error creating post: %v", err)
		}
	}

	log.Printf("Saved %d posts from %s", len(rssFeed.Channel.Item), feed.Name)
	return nil
}

// parsePublishedDate parser RSS dato-formater
func parsePublishedDate(dateStr string) (sql.NullTime, error) {
	// RFC1123Z er standard RSS format
	t, err := time.Parse(time.RFC1123Z, dateStr)
	if err == nil {
		return sql.NullTime{Time: t, Valid: true}, nil
	}

	// Prøv RFC1123 (uten timezone)
	t, err = time.Parse(time.RFC1123, dateStr)
	if err == nil {
		return sql.NullTime{Time: t, Valid: true}, nil
	}

	// Returner NULL hvis parsing feiler
	return sql.NullTime{Valid: false}, err
}
