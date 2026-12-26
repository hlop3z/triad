package functions

import "fmt"

// region options

type Options struct {
	Port  int  // 0 means 5432
	NoTLS bool // named so that false is the safe default
}

func connect(host string, opts Options) string {
	if opts.Port == 0 {
		opts.Port = 5432
	}
	return fmt.Sprintf("%s:%d tls=%t", host, opts.Port, !opts.NoTLS)
}

// endregion

// region variadic

func add(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// endregion

// region closure

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// endregion

func Example() {
	// region call
	fmt.Println(connect("db", Options{NoTLS: true})) // db:5432 tls=false
	// endregion

	// region spread
	nums := []int{1, 2, 3}
	fmt.Println(add(nums...)) // 6
	// endregion

	tick := counter()
	fmt.Println(tick(), tick())
	// Output:
	// db:5432 tls=false
	// 6
	// 1 2
}
