package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type LocationArea struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func commandExplore(cfg *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("you must provide a location name")
	}
	name := args[0]
	fmt.Printf("Exploring %s...\n", name)
	url := "https://pokeapi.co/api/v2/location-area/" + name

	data, ok := cfg.cache.Get(url)
	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return err
		}

		defer res.Body.Close()

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}

	}

	var locationArea LocationArea
	if err := json.Unmarshal(data, &locationArea); err != nil {
		return err
	}

	if !ok {
		cfg.cache.Add(url, data)
	}

	fmt.Printf("Found Pokemon:\n")
	for _, area := range locationArea.PokemonEncounters {
		fmt.Printf(" - %s\n", area.Pokemon.Name)
	}

	return nil
}
