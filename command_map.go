package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Page struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
	} `json:"results"`
}

func commandMap(cfg *config) error {
	url := "https://pokeapi.co/api/v2/location-area/"

	if cfg.next != nil {
		url = *cfg.next
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	var page Page
	if err := json.Unmarshal(data, &page); err != nil {
		return err
	}

	cfg.next = page.Next
	cfg.previous = page.Previous

	for _, loc := range page.Results {
		fmt.Println(loc.Name)
	}

	return nil

}

func commandMapb(cfg *config) error {
	if cfg.previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	url := *cfg.previous

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	var page Page
	if err := json.Unmarshal(data, &page); err != nil {
		return err
	}

	cfg.next = page.Next
	cfg.previous = page.Previous

	for _, loc := range page.Results {
		fmt.Println(loc.Name)
	}

	return nil
}
