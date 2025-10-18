package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/yhuet/pokedexcli/internal/pokeapi"
	"github.com/yhuet/pokedexcli/internal/pokecache"
)

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

type config struct {
	Next     *string
	Previous *string
	Cache    pokecache.Cache
	Pokedex  map[string]pokeapi.PokeAPIPokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(conf *config, argv []string) error
}

func getCommands() map[string]cliCommand {
	var commands = map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Displays the next locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous locations",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "List Pokémons at location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a Pokémon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inpect a Pokémon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Shows caught Pokémons",
			callback:    commandPokedex,
		},
	}
	return commands
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()
	conf := &config{
		Cache:   pokecache.NewCache(5 * time.Minute),
		Pokedex: make(map[string]pokeapi.PokeAPIPokemon),
	}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := scanner.Text()
		input := cleanInput(text)
		if len(input) == 0 {
			continue
		}
		command, ok := commands[input[0]]
		if ok {
			err := command.callback(conf, input)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
