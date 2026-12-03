package main

import (
	"fmt"
	"gator/internal/config"
	"log"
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

	// Set current user name to yours
	c.SetUser("bernardo")

	// Read config file again and print contents of the config struct
	c, err = config.Read()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(c.DBURL)
}
