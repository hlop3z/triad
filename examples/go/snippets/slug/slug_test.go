package slug

import (
	"fmt"
	"testing"
)

// region example
func ExampleMake() {
	fmt.Println(Make("Hello  World"))
	// Output: hello-world
}

// endregion

// region bench
func BenchmarkMake(b *testing.B) {
	for b.Loop() {
		Make("Hello  World")
	}
}

// endregion
