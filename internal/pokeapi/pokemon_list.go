package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/yhuet/pokedexcli/internal/pokecache"
)

func GetLocationFull(location string, cache *pokecache.Cache) (PokeAPILocationFull, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + location

	body, hit := cache.Get(url)
	if !hit {
		res, err := http.Get(url)
		if err != nil {
			return PokeAPILocationFull{}, fmt.Errorf("error GETing response: %w", err)
		}

		defer res.Body.Close()

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return PokeAPILocationFull{}, fmt.Errorf("error reading body: %w", err)
		}

		cache.Add(url, body)
	}
	var data PokeAPILocationFull
	err := json.Unmarshal(body, &data)
	if err != nil {
		return PokeAPILocationFull{}, fmt.Errorf("error decoding: %w", err)
	}

	return data, nil

}
