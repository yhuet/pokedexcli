package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/yhuet/pokedexcli/internal/pokeapi"
)

func commandCatch(conf *config, argv []string) error {
	pokemon := argv[1]

	data, err := pokeapi.GetPokemonInfo(pokemon, &conf.Cache)
	if err != nil {
		return err
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	n := r.Intn(data.BaseExperience)

	caught := n < 80
	fmt.Printf("Throwing a Pokeball at %s...\n", data.Name)
	if caught {
		conf.Pokedex[data.Name] = data
		fmt.Printf("%s was caught!\n", data.Name)
	} else {
		fmt.Printf("%s escaped!\n", data.Name)
	}

	return nil
}
