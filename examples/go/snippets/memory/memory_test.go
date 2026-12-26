package memory

import (
	"fmt"
	"slices"
)

type Point struct{ X int }

func Example_assign() {
	// region assign
	a := Point{X: 1}
	b := a // a full copy
	b.X = 9
	fmt.Println(a.X) // 1

	p := &a // a pointer: shares a
	p.X = 9
	fmt.Println(a.X) // 9
	// endregion

	// Output:
	// 1
	// 9
}

func Example_copy() {
	// region copy
	rows := []int{1, 2}
	same := rows // copies the slice header, not the elements
	other := slices.Clone(rows)
	rows[0] = 9
	fmt.Println(same, other) // [9 2] [1 2]
	// endregion

	// Output: [9 2] [1 2]
}

// region change

func moveRight(point *Point) { // without the *, it would change a copy
	point.X++
}

// endregion

func Example_change() {
	point := Point{X: 1}
	moveRight(&point)
	fmt.Println(point.X)
	// Output: 2
}
