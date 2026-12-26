package collections

import (
	"fmt"
	"slices"
)

func Example_list() {
	// region list
	nums := []int{3, 1, 2}
	nums = append(nums, 4) // keep the result
	slices.Sort(nums)
	first, last := nums[0], nums[len(nums)-1]
	middle := nums[1:3] // shares memory with nums
	hasTwo := slices.Contains(nums, 2)
	// endregion
	fmt.Println(nums, first, last, middle, hasTwo)
	// Output: [1 2 3 4] 1 4 [2 3] true
}

func Example_dict() {
	// region dict
	ages := map[string]int{"Ada": 36}
	ages["Lin"] = 29
	ages["Ada"]++ // a missing key counts as 0
	delete(ages, "Lin")
	for name, age := range ages { // random order
		fmt.Println(name, age)
	}
	// endregion

	// Output: Ada 37
}

func Example_set() {
	// region set
	seen := map[string]bool{"a": true, "b": true} // no built-in set
	seen["c"] = true
	var both []string
	for _, item := range []string{"b", "c", "z"} {
		if seen[item] {
			both = append(both, item)
		}
	}
	// endregion
	fmt.Println(both)
	// Output: [b c]
}

// region tuple

func minMax(nums []int) (low, high int) {
	return slices.Min(nums), slices.Max(nums)
}

// endregion

func Example_tuple() {
	low, high := minMax([]int{3, 1, 2})
	fmt.Println(low, high)
	// Output: 1 3
}
