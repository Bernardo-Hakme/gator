package main

import (
	"fmt"
	"gator/internal/config"
	"log"
	"os"
)

type state struct {
	config *config.Config
}

func main() {
	// Read config file
	c, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	// Create new instance of state struct
	s := &state{config: &c}

	// create new instance of commands struct (w/ initialized map of handler functions
	cmds := commands{cmdNames: make(map[string]func(*state, command) error)}

	// register handler function for the login command
	cmds.register("login", handlerLogin)

	// get cli args passed by user
	args := os.Args[:]
	if len(args) < 2 {
		log.Fatal("too few arguments")
	}

	// Create command instance
	loginCmd := command{
		name: args[1],
		args: args[2:],
	}

	// Run given command and print errors returned
	err = cmds.run(s, loginCmd)
	if err != nil {
		log.Fatal(err)
	}

	// Read config file again and print contents of the config struct
	c, err = config.Read()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(c.DBURL)
}
