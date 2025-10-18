package main

import (
	"fmt"

	"github.com/yhuet/pokedexcli/internal/pokeapi"
)

func commandExplore(conf *config, argv []string) error {
	location := argv[1]

	data, err := pokeapi.GetLocationFull(location, &conf.Cache)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", location)
	for _, result := range data.PokemonEncounters {
		fmt.Println(" - " + result.Pokemon.Name)
	}

	return nil
}
