package shared

import (
	"fmt"
	"sync"
)

// region counter

type Counter struct {
	mu   sync.Mutex // guards hits
	hits map[string]int
}

func NewCounter() *Counter {
	return &Counter{hits: make(map[string]int)}
}

func (c *Counter) Add(page string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.hits[page]++
}

func (c *Counter) Get(page string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits[page]
}

// endregion

// region use

func count() int {
	counter := NewCounter()
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { counter.Add("/") })
	}
	wg.Wait()
	return counter.Get("/")
}

// endregion

func Example() {
	fmt.Println(count())
	// Output: 50
}
