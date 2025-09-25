package main

import (
	"context"
	"fmt"
	"time"

	"github.com/kurai1979/gator/internal/database"
)

func followFeedHandler(s *state, cmd command) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("invalid number of arguments")
	}

	feedUrl := cmd.Args[0]

	user, err := s.db.GetUserByName(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return fmt.Errorf("couldn't find user: %w", err)
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), feedUrl)
	if err != nil {
		return fmt.Errorf("couldn't find feed: %w", err)
	}

	newFeedFollow := database.CreateFeedFollowParams{
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	createdFeedFollow, err := s.db.CreateFeedFollow(context.Background(), newFeedFollow)
	if err != nil {
		return fmt.Errorf("couldn't create feed follow: %w", err)
	}

	fmt.Printf("Created feed follow: %v\n", createdFeedFollow)
	return nil
}

func getFollowingFeedsHandler(s *state, cmd command) error {
	user, err := s.db.GetUserByName(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return fmt.Errorf("couldn't find user: %w", err)
	}

	feedFollows, err := s.db.GetFeedFollowsForUser(context.Background(), user.Name)
	if err != nil {
		return fmt.Errorf("couldn't get feed follows: %w", err)
	}
	for _, feedFollow := range feedFollows {
		fmt.Printf("Following feed: %s\n", feedFollow.FeedName)
	}

	return nil
}
