package main

import _ "github.com/lib/pq"

import (
	"fmt"
	"os"
	"database/sql"
	"github.com/drprofwallaby/gator/internal/config"
	"github.com/drprofwallaby/gator/internal/database"
)

func main() {
	s := state{}
	cfg, err := config.Read()
	s.config = &cfg
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	db, err := sql.Open("postgres", s.config.DBUrl)
	s.db = database.New(db)

	cmds := commands{}
	cmds.handlers = map[string]func(*state, command) error{}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))
	
	input := os.Args
	if len(input) < 2 {
		fmt.Println("Error: no arguments provided.")
		os.Exit(1)
	}
	args := input[1:]
	cmd := command{
		name: 	   args[0],
		arguments: args[1:],
	}
	err = cmds.run(&s, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}