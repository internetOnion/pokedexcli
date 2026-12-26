package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type MapResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *config) error {
	client := &http.Client{}
	url := cfg.Next

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	var mapRes MapResponse
	if err := json.Unmarshal(body, &mapRes); err != nil {
		return err
	}

	for _, r := range mapRes.Results {
		fmt.Println(r.Name)
	}

	cfg.Next = mapRes.Next
	cfg.Previous = url

	return nil
}
