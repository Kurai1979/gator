package main

import (
	"context"
	"fmt"
	"time"

	"github.com/kurai1979/gator/internal/database"
)

func AddFeedHandler(s *state, cmd command) error {
	if len(cmd.Args) < 2 {
		return fmt.Errorf("invalid number of arguments")
	}

	feedName := cmd.Args[0]
	url := cmd.Args[1]

	user, err := s.db.GetUserByName(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return fmt.Errorf("couldn't find user: %w", err)
	}

	newFeed := database.CreateFeedParams{
		UserID:    user.ID,
		Name:      feedName,
		Url:       url,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	createdFeed, err := s.db.CreateFeed(context.Background(), newFeed)
	if err != nil {
		return fmt.Errorf("couldn't create feed: %w", err)
	}

	fmt.Printf("Created feed: %v\n", createdFeed)

	return nil
}

func listFeedsHandler(s *state, cmd command) error {
	feeds, err := s.db.ListFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't get feeds: %w", err)
	}

	for _, feed := range feeds {
		fmt.Printf("Feed: %s, URL: %s Username:%s\n", feed.Name, feed.Url, feed.Username)
	}

	return nil
}
