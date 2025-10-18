package main

import (
	"errors"
	"fmt"

	"github.com/yhuet/pokedexcli/internal/pokeapi"
)

func commandMap(conf *config, argv []string) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	if conf.Next != nil {
		url = *conf.Next
	}

	data, err := pokeapi.GetLocationSimple(url, &conf.Cache)
	if err != nil {
		return err
	}

	conf.Next = data.Next
	conf.Previous = data.Previous

	for _, result := range data.Results {
		fmt.Println(result.Name)
	}

	return nil
}
func commandMapB(conf *config, argv []string) error {
	url := ""
	if conf.Previous != nil {
		url = *conf.Previous
	} else {
		return errors.New("no previous data")
	}

	data, err := pokeapi.GetLocationSimple(url, &conf.Cache)
	if err != nil {
		return err
	}

	conf.Next = data.Next
	conf.Previous = data.Previous

	for _, result := range data.Results {
		fmt.Println(result.Name)
	}

	return nil
}
