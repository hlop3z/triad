package basics

import (
	"fmt"
	"strconv"
	"strings"
)

func Example_variables() {
	// region variables
	const maxUsers = 100 // fixed at compile time
	name := "Ada"        // the type is inferred, and can't change
	var count int        // starts at 0
	count++
	// endregion
	fmt.Println(maxUsers, name, count)
	// Output: 100 Ada 1
}

func Example_strings() {
	// region strings
	name := "José"
	greeting := fmt.Sprintf("Hi, %s!", name)
	fmt.Println(len(name))         // 5: bytes
	fmt.Println(len([]rune(name))) // 4: characters
	fmt.Println(string([]rune(name)[3]))
	fmt.Println(strings.Split("a,b", ","))
	// endregion
	fmt.Println(greeting)
	// Output:
	// 5
	// 4
	// é
	// [a b]
	// Hi, José!
}

func Example_convert() {
	// region convert
	n, err := strconv.Atoi("42")
	if err != nil {
		panic(err)
	}
	text := strconv.Itoa(n)
	ratio := float64(n) / 5 // 8.4
	whole := n / 5          // 8: int / int gives an int
	// endregion
	fmt.Println(text, ratio, whole)
	// Output: 42 8.4 8
}

func Example_control() {
	n := 7
	// region control
	size := "small" // no one-line if/else
	if n > 5 {
		size = "big"
	}

	total := 0
	for i := range 3 {
		total += i
	}

	for total < 10 { // `for` is also the while loop
		total++
	}
	// endregion
	fmt.Println(size, total)
	// Output: big 10
}
