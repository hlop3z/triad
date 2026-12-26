package generics

import "fmt"

// region function

func indexBy[K comparable, V any](items []V, key func(V) K) map[K]V {
	index := make(map[K]V, len(items))
	for _, item := range items {
		index[key(item)] = item
	}
	return index
}

// endregion

// region type

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	var item T // the zero value of T
	if len(s.items) == 0 {
		return item, false
	}
	last := len(s.items) - 1
	item, s.items = s.items[last], s.items[:last]
	return item, true
}

// endregion

func Example() {
	fmt.Println(indexBy([]string{"go", "rust"}, func(s string) int { return len(s) }))
	var stack Stack[int]
	stack.Push(1)
	fmt.Println(stack.Pop())
	fmt.Println(stack.Pop())
	// Output:
	// map[2:go 4:rust]
	// 1 true
	// 0 false
}
