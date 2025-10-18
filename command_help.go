package main

import "fmt"

func commandHelp(conf *config, argv []string) error {
	commands := getCommands()

	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	for name, command := range commands {
		fmt.Printf("%s: %s\n", name, command.description)
	}
	return nil
}
