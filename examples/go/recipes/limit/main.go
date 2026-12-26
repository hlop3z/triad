package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Result[R any] struct {
	Value R
	Err   error
}

// runAll runs work on every item. Results keep the order of the items.
func runAll[T, R any](
	ctx context.Context, items []T, limit int, work func(context.Context, T) (R, error),
) []Result[R] {
	results := make([]Result[R], len(items))
	slots := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i, item := range items {
		slots <- struct{}{} // waits while every slot is taken
		wg.Go(func() {
			defer func() { <-slots }()
			value, err := work(ctx, item)
			results[i] = Result[R]{value, err} // one failure doesn't stop the others
		})
	}
	wg.Wait()
	return results
}

func resize(ctx context.Context, name string) (string, error) {
	select {
	case <-time.After(10 * time.Millisecond): // stands in for real work
	case <-ctx.Done():
		return "", ctx.Err()
	}
	if strings.HasSuffix(name, ".txt") {
		return "", fmt.Errorf("%s is not an image", name)
	}
	return "small-" + name, nil
}

func main() {
	names := []string{"a.png", "notes.txt", "b.png"}
	for _, result := range runAll(context.Background(), names, 2, resize) {
		if result.Err != nil {
			fmt.Println("error:", result.Err)
			continue
		}
		fmt.Println(result.Value)
	}
}
