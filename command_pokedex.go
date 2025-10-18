package main

import "fmt"

func commandPokedex(conf *config, argv []string) error {

	if len(conf.Pokedex) == 0 {
		return fmt.Errorf("you have not caught any pokemon")
	}

	fmt.Println("Your Pokedex:")
	for k := range conf.Pokedex {
		fmt.Println(" -", k)
	}

	return nil
}
