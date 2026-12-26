package concurrency

import (
	"fmt"
	"sync"
)

// region channel

func produce(numbers chan<- int) {
	defer close(numbers) // no more items
	for n := range 3 {
		numbers <- n // waits while the channel is full
	}
}

func consume() int {
	numbers := make(chan int, 1)
	go produce(numbers)

	total := 0
	for n := range numbers { // ends when the channel closes
		total += n
	}
	return total
}

// endregion

// region cpu

func countPrimes(limit int) int {
	count := 0
candidates:
	for n := 2; n < limit; n++ {
		for d := 2; d < n; d++ {
			if n%d == 0 {
				continue candidates
			}
		}
		count++
	}
	return count
}

func countAll(limits []int) []int {
	counts := make([]int, len(limits))
	var wg sync.WaitGroup
	for i, limit := range limits {
		wg.Go(func() { counts[i] = countPrimes(limit) }) // each writes its own slot
	}
	wg.Wait()
	return counts
}

// endregion

func Example() {
	fmt.Println(consume())
	fmt.Println(countAll([]int{10, 20}))
	// Output:
	// 3
	// [4 8]
}
