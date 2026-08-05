package main

import (
	"log"
	"time"
	"errors"
	"context"
	"strings"
	"database/sql"
	"github.com/drprofwallaby/gator/internal/config"
	"github.com/drprofwallaby/gator/internal/database"
	"github.com/google/uuid"
)

type state struct{
	db *database.Queries
	config *config.Config
}

type command struct{
	name 	  string
	arguments []string
}

type commands struct{
	handlers map[string]func(*state, command) error
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		u, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, u)
	}
}

func scrapeFeeds(s *state) error {
	log.Println("scrapeFeeds started...")
	f, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		log.Println("Error getting next feed:", err)
		return err
	}
	log.Printf("Fetching feed: %s (%s)", f.Name, f.Url)
	err = s.db.MarkFeedFetched(context.Background(), f.ID)
	if err != nil {
		return err
	}
	rssFeed, err := fetchFeed(context.Background(), f.Url)
	if err != nil {
		return err
	}
	for _, item := range rssFeed.Channel.Item {
		iDescription := sql.NullString{}
		iPubDate := sql.NullTime{}

		if item.Description != "" {
			iDescription = sql.NullString{
				String: item.Description,
				Valid: true,
			}
		}
		pubDate, err := time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil {
			pubDate, err = time.Parse(time.RFC1123, item.PubDate)
		}
		
		if err == nil {
			iPubDate.Time = pubDate
			iPubDate.Valid = true
		} else {
			iPubDate.Valid = false
		}

		args := database.CreatePostParams{
			ID: uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Title: item.Title,
			Url: item.Link,
			Description: iDescription,
			PublishedAt: iPubDate,
			FeedID: f.ID,
		}
		_, err = s.db.CreatePost(context.Background(), args)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
				continue
			}
			log.Printf("Failed to create post: %v", err)
			continue
		}
	}
	return nil
}

func (c *commands) run(s *state, cmd command) error {
	handler, ok := c.handlers[cmd.name]
	if !ok {
		return errors.New("Command not found.")
	}
	return handler(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.handlers[name] = f
}