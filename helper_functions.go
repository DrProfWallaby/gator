package main

import (
	"fmt"
	"errors"
	"context"
	"github.com/drprofwallaby/gator/internal/config"
	"github.com/drprofwallaby/gator/internal/database"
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
	f, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	err = s.db.MarkFeedFetched(context.Background(), f.ID)
	if err != nil {
		return err
	}
	rssFeed, err := fetchFeed(context.Background(), f.Url)
	if err != nil {
		return err
	}
	for _, item := range rssFeed.Channel.Item {
		fmt.Println(item.Title)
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