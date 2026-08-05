package main

import (
	"os"
	"log"
	"fmt"
	"time"
	"strconv"
	"errors"
	"context"
	"github.com/drprofwallaby/gator/internal/database"
	"github.com/google/uuid"
)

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
	if len(cmd.arguments) <= 0 {
		return errors.New("Please specify how often you would like to check for new posts. (For example 'agg 1s', 'agg 1m', or 'agg 1h')")
	}
	timeBetweenReqs, err := time.ParseDuration(cmd.arguments[0])
	if err != nil {
		return err
	}
	ticker := time.NewTicker(timeBetweenReqs)
	fmt.Printf("Collecting feeds every %s...\n", timeBetweenReqs)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
		log.Println("Found a feed to fetch!")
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
User ID: %v`, f.ID, f.CreatedAt, f.UpdatedAt, f.Name, f.Url, f.UserID)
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

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	var err error
	if len(cmd.arguments) >= 1 {
		var err error
		limit, err = strconv.Atoi(cmd.arguments[0])
		if err != nil {
			limit = 2
		}
	}
	args := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit: int32(limit),
	}
	posts, err := s.db.GetPostsForUser(context.Background(), args)
	if err != nil {
		return err
	}
	for _, post := range posts {
		fmt.Printf("Title: %v\n Link: %v\nDescription:\n  %v\n", post.Title, post.Url, post.Description.String)
	}
	return nil
}