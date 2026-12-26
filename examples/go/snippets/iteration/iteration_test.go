package iteration

import (
	"fmt"
	"iter"
	"slices"
	"strings"
)

type User struct {
	Name   string
	Active bool
}

// region pipeline

func activeNames(users []User) []string {
	var names []string
	for _, user := range users {
		if user.Active {
			names = append(names, strings.ToUpper(user.Name))
		}
	}
	slices.Sort(names)
	return names
}

// endregion

// region lazy

func countdown(start int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for ; start > 0; start-- {
			if !yield(start) {
				return // the caller's loop stopped early
			}
		}
	}
}

// endregion

func Example() {
	fmt.Println(activeNames([]User{{"Lin", true}, {"Bob", false}, {"Ada", true}}))
	for n := range countdown(3) {
		fmt.Println(n)
	}
	names := []string{"Ada", "Lin"}
	// region index
	for i, name := range names {
		fmt.Printf("%d: %s\n", i, name)
	}
	// endregion

	// Output:
	// [ADA LIN]
	// 3
	// 2
	// 1
	// 0: Ada
	// 1: Lin
}
