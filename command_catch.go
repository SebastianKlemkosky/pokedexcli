package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
)

type Pokemon struct {
	Name       string `json:"name"`
	Experience int    `json:"base_experience"`
	Height     int    `json:"height"`
	Weight     int    `json:"weight"`
	Types      []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`

		Stat struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
}

func commandCatch(cfg *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("you must provide a pokemon name")
	}
	name := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	url := "https://pokeapi.co/api/v2/pokemon/" + name
	data, ok := cfg.cache.Get(url)
	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return err
		}

		defer res.Body.Close()
		if res.StatusCode == http.StatusNotFound {
			return fmt.Errorf("%s is not a valid pokemon name", name)
		}
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status: %d", res.StatusCode)
		}
		data, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}

	}

	var pokemon Pokemon
	if err := json.Unmarshal(data, &pokemon); err != nil {
		return err
	}

	if !ok {
		cfg.cache.Add(url, data)
	}

	roll := rand.Intn(500)
	if roll < pokemon.Experience {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	} else {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		cfg.pokedex[pokemon.Name] = pokemon
		fmt.Printf("You may now inspect it with the inspect command.\n")
	}
	return nil
}
