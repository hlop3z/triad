package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

var ErrNotFound = errors.New("user not found")

func fetchUser(
	ctx context.Context, client *http.Client, baseURL string, id int,
) (User, error) {
	url := fmt.Sprintf("%s/users/%d", baseURL, id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return User{}, fmt.Errorf("fetch user %d: %w", id, err)
	}
	res, err := client.Do(req)
	if err != nil { // includes timeouts, but not 4xx or 5xx
		return User{}, fmt.Errorf("fetch user %d: %w", id, err)
	}
	defer res.Body.Close()

	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return User{}, ErrNotFound
	default:
		return User{}, fmt.Errorf("fetch user %d: unexpected status %s", id, res.Status)
	}
	var user User
	if err := json.NewDecoder(res.Body).Decode(&user); err != nil {
		return User{}, fmt.Errorf("fetch user %d: decode: %w", id, err)
	}
	return user, nil
}

func main() {
	const baseURL = "https://jsonplaceholder.typicode.com"
	client := &http.Client{Timeout: 5 * time.Second} // the default client never times out
	user, err := fetchUser(context.Background(), client, baseURL, 1)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(user.Name)
}
