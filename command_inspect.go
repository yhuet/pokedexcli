package main

import "fmt"

func commandInspect(conf *config, argv []string) error {
	pokemon := argv[1]

	data, ok := conf.Pokedex[pokemon]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}

	fmt.Printf("Name: %v\nHeight: %v\nWeight: %v\n", data.Name, data.Height, data.Weight)
	fmt.Println("Stats:")
	for _, v := range data.Stats {
		fmt.Printf("  -%v: %v\n", v.Stat.Name, v.BaseStat)
	}
	fmt.Println("Types:")
	for _, v := range data.Types {
		fmt.Printf("  - %v\n", v.Type.Name)
	}

	return nil
}
