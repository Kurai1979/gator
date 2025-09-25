package main

import (
	"context"
	"fmt"
)

const feed = "https://www.wagslane.dev/index.xml"

func handlerFeed(s *state, cmd command) error {

	feed, err := fetchFeed(context.Background(), feed)
	if err != nil {
		return fmt.Errorf("fetch feed error: %w", err)
	}

	fmt.Printf("%+v\n", feed)

	return nil

}
