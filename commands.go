package main

import (
	"os"
	"fmt"
	"time"
	"errors"
	"context"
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

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) <= 0 {
		return errors.New("No username provided.")
	}
	u, err := s.db.GetUser(context.Background(), cmd.arguments[0])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	err = s.config.SetUser(u.Name)
	if err != nil {
		return err
	}
	fmt.Printf("User set to: %v\n", cmd.arguments[0])
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) <= 0 {
		return errors.New("No username provided.")
	}
	args := database.CreateUserParams{
		ID:		   uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: 	   cmd.arguments[0],
	}
	u, err:= s.db.CreateUser(context.Background(), args)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	s.config.SetUser(u.Name)
	fmt.Printf("User '%v' created:\nID: %v\nCreated At:%v\nUpdated At:%v\n", u.Name, u.ID, u.CreatedAt, u.UpdatedAt)
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Couldn't delete users: %w", err)
	}
	fmt.Println("Reset successful")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, user := range users {
		if user.Name == s.config.CurrentUserName {
			fmt.Printf("* %v (current)\n", user.Name)
		}else{
			fmt.Printf("* %v\n", user.Name)
		}
	}
	return nil
}

func handlerAgg(s *state, cmd command) error {
	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}
	fmt.Printf("Title: %v\nLink: %v\nDescription: %v\nItems:\n", feed.Channel.Title, feed.Channel.Link, feed.Channel.Description)
	for _, item := range feed.Channel.Item {
		fmt.Printf("Title: %v\n", item.Title)
		fmt.Printf("Link: %v\n", item.Link)
		fmt.Printf("Description: %v\n", item.Description)
		fmt.Printf("PubDate: %v\n", item.PubDate)
	}
	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) < 2 {
		return errors.New("Please provide the name and the URL of the feed you want to add (in that order)")
	}

	args := database.CreateFeedParams{
		ID:		   uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: 	   cmd.arguments[0],
		Url:	   cmd.arguments[1],
		UserID:	   user.ID,
	}
	f, err := s.db.CreateFeed(context.Background(), args)
	if err != nil {
		return err
	}
	fFArgs := database.CreateFeedFollowParams{
		ID: 	   uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    f.ID,
	}
	_, err = s.db.CreateFeedFollow(context.Background(), fFArgs)
	if err != nil {
		return err
	}
	fmt.Printf(`ID: %v
	Created at: %v
	Updated at: %v
	Name: %s
	URL: %s
	User ID: %v
	`, f.ID, f.CreatedAt, f.UpdatedAt, f.Name, f.Url, f.UserID)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feedRows, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for i, row := range feedRows {
		fmt.Printf("%d. %v\n  URL: %v\n  Added by: %v\n", i + 1, row.Name, row.Url, row.Name_2)
	}
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) <= 0 {
		return errors.New("Please provide the URL of the feed you want to follow.")
	}
	f, err := s.db.GetFeed(context.Background(), cmd.arguments[0])
	if err != nil {
		return err
	}
	args := database.CreateFeedFollowParams{
		ID: 	   uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    f.ID,
	}
	followRow, err := s.db.CreateFeedFollow(context.Background(), args)
	if err != nil {
		return err
	}
	fmt.Printf("Feed followed: %v\nCurrent User: %v\n", followRow.FeedName, followRow.UserName)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	fmt.Printf("%v is following:\n", user.Name)
	for _, feed := range follows {
		fmt.Printf("  - %v\n", feed.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) <= 0 {
		return errors.New("What are you trying to unfollow?")
	}
	f, err := s.db.GetFeed(context.Background(), cmd.arguments[0])
	if err != nil {
		return err
	}
	args := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: f.ID,
	}
	err = s.db.DeleteFeedFollow(context.Background(), args)
	if err != nil {
		return err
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