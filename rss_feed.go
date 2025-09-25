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
	client := &http.Client{}
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("User-Agent", "GatorRSS/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var xmlFeed RSSFeed

	body, err := io.ReadAll(resp.Body)

	err = xml.Unmarshal(body, &xmlFeed)
	if err != nil {
		return nil, err
	}

	// Unescape HTML entities in channel data
	xmlFeed.Channel.Title = html.UnescapeString(xmlFeed.Channel.Title)
	xmlFeed.Channel.Description = html.UnescapeString(xmlFeed.Channel.Description)

	// Unescape HTML entities in each item
	for i := range xmlFeed.Channel.Item {
		xmlFeed.Channel.Item[i].Title = html.UnescapeString(xmlFeed.Channel.Item[i].Title)
		xmlFeed.Channel.Item[i].Description = html.UnescapeString(xmlFeed.Channel.Item[i].Description)
	}

	return &xmlFeed, nil
}
