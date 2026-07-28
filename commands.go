package main
import (
	"fmt"
	"errors"
	"github.com/drprofwallaby/gator/internal/config"
)

type state struct{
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
	err := s.config.SetUser(cmd.arguments[0])
	if err != nil {
		return err
	}
	fmt.Printf("User set to: %v\n", cmd.arguments[0])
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