package main

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"github.com/kurai1979/gator/internal/database"
)

func browseHandler(s *state, cmd command, user database.User) error {
	limit := 2 // Default limit

	// Parse limit from arguments if provided
	if len(cmd.Args) > 0 {
		parsedLimit, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}
		if parsedLimit <= 0 {
			return fmt.Errorf("limit must be positive")
		}
		limit = parsedLimit
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("couldn't get posts: %w", err)
	}

	if len(posts) == 0 {
		fmt.Println("No posts found. Follow some feeds and run 'agg' to fetch posts!")
		return nil
	}

	fmt.Printf("Found %d post(s):\n\n", len(posts))

	for _, post := range posts {
		fmt.Printf("Title: %s\n", getStringValue(post.Title))
		fmt.Printf("URL: %s\n", post.Url)
		fmt.Printf("Feed: %s\n", post.FeedName)

		if post.PublishedAt.Valid {
			fmt.Printf("Published: %s\n", post.PublishedAt.Time.Format("January 2, 2006 at 3:04 PM"))
		}

		if post.Description.Valid && post.Description.String != "" {
			description := post.Description.String
			if len(description) > 200 {
				description = description[:200] + "..."
			}
			fmt.Printf("Description: %s\n", description)
		}

		fmt.Println("---")
	}

	return nil
}

// Helper function to safely get string value from sql.NullString
func getStringValue(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return "Untitled"
}
