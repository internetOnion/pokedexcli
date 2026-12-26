package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func commandMapB(cfg *config) error {
	client := &http.Client{}
	url := cfg.Previous
	if url == "" {
		fmt.Println("you're on the first page")
		return nil
	}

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
	cfg.Previous = mapRes.Previous

	return nil
}
