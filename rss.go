package main

import (
	"io"
	"html"
	"context"
	"encoding/xml"
	"net/http"
)

type RSSFeed struct {
	Channel struct {
		Title 		string `xml:"title"`
		Link 		string `xml:"link"`
		Description string `xml:"description"`
		Item 		[]RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title 		string `xml:"title"`
	Link 		string `xml:"link"`
	Description string `xml:"description"`
	PubDate 	string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	rfeed := RSSFeed{}
	client := http.Client{}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gator")
	
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	err = xml.Unmarshal(body, &rfeed)
	if err != nil {
		return nil, err
	}

	rfeed.Channel.Title = html.UnescapeString(rfeed.Channel.Title)
	rfeed.Channel.Description = html.UnescapeString(rfeed.Channel.Description)
	for i, item := range rfeed.Channel.Item {
		rfeed.Channel.Item[i].Title = html.UnescapeString(item.Title)
		rfeed.Channel.Item[i].Description = html.UnescapeString(item.Description)
	}
	return &rfeed, nil
}