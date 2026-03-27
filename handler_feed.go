package main

import (
	"context"
	"errors"
	"fmt"
	"gator/internal/database"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// handlerAgg henter og viser en RSS feed
func handlerAgg(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <time_between_reqs>", cmd.Name)
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}

	fmt.Printf("Collecting feed every %s\n", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		err := scrapeFeeds(s)
		if err != nil {
			fmt.Printf("Error scraping feeds: %v\n", err)
		}
	}
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	// TODO: Valider at du har 2 argumenter (name og url)
	if len(cmd.Args) != 2 {
		return errors.New("addfeed command takes 2 arguments: name and url")
	}
	name := cmd.Args[0]
	url := cmd.Args[1]

	feedParams := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	}
	// TODO: Print feed-info
	createdFeed, err := s.db.CreateFeed(context.Background(), feedParams)
	if err != nil {
		return fmt.Errorf("failed to create feed in database: %w", err)
	}

	fmt.Printf("Created feed:\nID: %s\nName: %s\nURL: %s\n", createdFeed.ID, createdFeed.Name, createdFeed.Url)

	// ✅ Legg til: Automatisk følg feeden
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		FeedID:    createdFeed.ID,
	})
	if err != nil {
		return fmt.Errorf("couldn't follow feed: %w", err)
	}

	fmt.Printf("Feed created and followed successfully!\n")
	fmt.Printf("Name: %s\n", createdFeed.Name)
	fmt.Printf("URL: %s\n", createdFeed.Url)

	return nil
}

func handlerListFeeds(s *state, cmd command) error {
	// TODO: Hent feeds fra database
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get feeds from database: %w", err)
	}

	// TODO: Print feed-info
	for _, feed := range feeds {
		userData, err := s.db.GetUserByID(context.Background(), feed.UserID)
		if err != nil {
			return fmt.Errorf("failed to get user for feed: %w", err)
		}
		fmt.Printf("Feed:\nID: %s\nName: %s\nURL: %s\nUser: %s\n", feed.ID, feed.Name, feed.Url, userData.Name)
	}

	return nil
}

// handlerFollow følger en feed basert på URL
func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <url>", cmd.Name)
	}
	url := cmd.Args[0]
	// Hent feed by URL
	// TODO: s.db.GetFeedByURL(context.Background(), url)
	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("failed to get feed by URL: %w", err)
	}

	// Opprett feed follow
	// TODO: s.db.CreateFeedFollow med params

	feedFollowParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}
	_, err = s.db.CreateFeedFollow(context.Background(), feedFollowParams)
	if err != nil {
		return fmt.Errorf("failed to create feed follow in database: %w", err)
	}

	// Print melding med feed navn og bruker navn
	fmt.Printf("User %s is now following feed %s\n", user.Name, feed.Name)

	return nil
}

// handlerFollowing viser alle feeds brukeren følger
func handlerFollowing(s *state, cmd command, user database.User) error {
	feedFollows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("failed to get feed follows for user: %w", err)
	}

	// Print alle feed navn
	fmt.Printf("Feeds followed by %s:\n", user.Name)
	for _, feedFollow := range feedFollows {
		fmt.Printf("Feed: %s\n", feedFollow.FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <url>", cmd.Name)
	}
	url := cmd.Args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("failed to get feed by URL: %w", err)
	}

	err = s.db.DeleteFeedFollowById(context.Background(), database.DeleteFeedFollowByIdParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to unfollow feed: %w", err)
	}

	fmt.Printf("User %s has unfollowed feed %s\n", user.Name, feed.Name)
	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2

	if len(cmd.Args) > 0 {
		parsedLimit, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}
		limit = parsedLimit
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("failed to get posts for user: %w", err)
	}

	fmt.Printf("\nFound %d posts for %s:\n", len(posts), user.Name)
	for i, post := range posts {
		fmt.Printf("\n[%d] %s\n", i+1, post.Title)
		fmt.Printf("    URL: %s\n", post.Url)
		if post.Description.Valid {
			desc := post.Description.String
			if len(desc) > 200 {
				desc = desc[:200] + "..."
			}
			fmt.Printf("    %s\n", desc)
		}
		if post.PublishedAt.Valid {
			fmt.Printf("    Published at: %s\n", post.PublishedAt.Time.Format("2006-01-02 15:04"))
		}
	}
	return nil
}
