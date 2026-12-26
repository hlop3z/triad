package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type Config struct {
	Host  string  `json:"host"`            // required, so we check it below
	Port  int     `json:"port"`            // optional, with a default
	Proxy *string `json:"proxy,omitempty"` // optional, and nil means not set
}

func parse(text string) (Config, error) {
	config := Config{Port: 8080} // a missing field leaves the default alone
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.DisallowUnknownFields() // an unknown field is an error
	if err := decoder.Decode(&config); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	if config.Host == "" {
		return Config{}, errors.New("parse config: host is required")
	}
	return config, nil
}

func main() {
	config, err := parse(`{"host": "localhost"}`)
	if err != nil {
		panic(err) // can't happen: the text above is valid
	}
	text, err := json.Marshal(config)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(text))

	for _, bad := range []string{`{"port": 80}`, `{"host": "a", "prot": 80}`} {
		if _, err := parse(bad); err != nil {
			fmt.Println(err)
		}
	}
}
