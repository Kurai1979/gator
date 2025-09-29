package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

func scrapeFeeds(s *state) {
	now := sql.NullTime{
		Time:  time.Now(),
		Valid: true,
	}
	feed, err := s.db.GetNextFeedToFetch(context.Background(), now)
	if err != nil {
		fmt.Printf("Error getting next feed to fetch: %v\n", err)
	}

	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		fmt.Printf("Error marking feed fetched: %v\n", err)
	}

	fetchedFeed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		fmt.Printf("Error fetching feed: %v\n", err)
		return
	}

	for _, item := range fetchedFeed.Channel.Item {
		fmt.Printf("Item: %s\n", item.Title)
	}
}
