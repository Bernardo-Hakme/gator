package main

import (
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	// if cmd.args empty --> return err
	if len(cmd.args) == 0 {
		return errors.New("no username provided")
	}

	// use state's access to config struct, to set user's name
	s.config.CurrentUserName = cmd.args[0]
	if s.config.CurrentUserName == "" {
		return errors.New("no user provided")
	}

	// print a success message
	fmt.Printf("Username set to: %s\n", s.config.CurrentUserName)
	return nil
}
