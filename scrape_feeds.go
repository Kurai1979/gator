package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/kurai1979/gator/internal/database"
)

func scrapeFeeds(s *state) {
	now := sql.NullTime{
		Time:  time.Now(),
		Valid: true,
	}
	feed, err := s.db.GetNextFeedToFetch(context.Background(), now)
	if err != nil {
		fmt.Printf("Error getting next feed to fetch: %v\n", err)
		return
	}

	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		fmt.Printf("Error marking feed fetched: %v\n", err)
		return
	}

	fetchedFeed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		fmt.Printf("Error fetching feed: %v\n", err)
		return
	}

	for _, item := range fetchedFeed.Channel.Item {
		// Parse the published date
		publishedAt := parseRSSTime(item.PubDate)

		// Create the post
		postParams := database.CreatePostParams{
			Title: sql.NullString{
				String: item.Title,
				Valid:  item.Title != "",
			},
			Url: item.Link,
			Description: sql.NullString{
				String: item.Description,
				Valid:  item.Description != "",
			},
			PublishedAt: publishedAt,
			FeedID:      feed.ID,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		_, err := s.db.CreatePost(context.Background(), postParams)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "UNIQUE constraint") {
				// Post with this URL already exists, ignore it
				continue
			}
			// Log other errors but continue processing
			log.Printf("Error creating post %q: %v", item.Title, err)
		}
	}
}

// parseRSSTime attempts to parse various RSS date formats
func parseRSSTime(dateStr string) sql.NullTime {
	if dateStr == "" {
		return sql.NullTime{Valid: false}
	}

	// Common RSS date formats
	formats := []string{
		time.RFC1123Z,               // "Mon, 02 Jan 2006 15:04:05 -0700"
		time.RFC1123,                // "Mon, 02 Jan 2006 15:04:05 MST"
		time.RFC822Z,                // "02 Jan 06 15:04 -0700"
		time.RFC822,                 // "02 Jan 06 15:04 MST"
		"2006-01-02T15:04:05Z07:00", // ISO 8601
		"2006-01-02 15:04:05",       // MySQL datetime
		"2006-01-02T15:04:05",       // ISO without timezone
	}

	for _, format := range formats {
		if parsedTime, err := time.Parse(format, dateStr); err == nil {
			return sql.NullTime{
				Time:  parsedTime,
				Valid: true,
			}
		}
	}

	// If we can't parse it, log the error but continue
	log.Printf("Could not parse date: %q", dateStr)
	return sql.NullTime{Valid: false}
}
