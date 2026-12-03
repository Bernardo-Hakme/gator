package main

import "fmt"

type command struct {
	name string
	args []string
}

type commands struct {
	cmdNames map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	// look up name in map
	f, ok := c.cmdNames[cmd.name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.name)
	}

	// if found call the function
	err := f(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmdNames[name] = f
}
