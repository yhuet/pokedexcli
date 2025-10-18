package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/yhuet/pokedexcli/internal/pokecache"
)

type PokeAPILocationSimple struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func GetLocationSimple(url string, cache *pokecache.Cache) (PokeAPILocationSimple, error) {

	body, hit := cache.Get(url)
	if !hit {
		res, err := http.Get(url)
		if err != nil {
			return PokeAPILocationSimple{}, fmt.Errorf("error GETing response: %w", err)
		}

		defer res.Body.Close()

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return PokeAPILocationSimple{}, fmt.Errorf("error reading body: %w", err)
		}

		cache.Add(url, body)
	}
	var data PokeAPILocationSimple
	err := json.Unmarshal(body, &data)
	if err != nil {
		return PokeAPILocationSimple{}, fmt.Errorf("error decoding: %w", err)
	}

	return data, nil
}
