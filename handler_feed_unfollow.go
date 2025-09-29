package main

import (
	"context"
	"fmt"

	"github.com/kurai1979/gator/internal/database"
)

func unFollowFeedHandler(s *state, cmd command, user database.User) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("invalid number of arguments")
	}

	feedUrl := cmd.Args[0]

	feed, err := s.db.GetFeedByUrl(context.Background(), feedUrl)
	if err != nil {
		return fmt.Errorf("couldn't find feed: %w", err)
	}

	unFollowFeedParams := database.UnfollowFeedParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	err = s.db.UnfollowFeed(context.Background(), unFollowFeedParams)
	if err != nil {
		return fmt.Errorf("couldn't unfollow feed: %w", err)
	}

	fmt.Printf("Successfully unfollowed feed '%s'\n", feed.Name)
	return nil
}
