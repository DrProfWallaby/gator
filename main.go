package main

import (
	"fmt"
	"os"
	"github.com/drprofwallaby/gator/internal/config"
)

func main() {
	s := state{}
	cfg, err := config.Read()
	s.config = &cfg
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	cmds := commands{}
	cmds.handlers = map[string]func(*state, command) error{}
	cmds.register("login", handlerLogin)
	input := os.Args
	if len(input) < 2 {
		fmt.Println("Error: no arguments provided.")
		os.Exit(1)
	}
	args := input[1:]
	login := command{
		name: 	   args[0],
		arguments: args[1:],
	}
	err = cmds.run(&s, login)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}