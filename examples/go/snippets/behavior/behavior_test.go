package behavior

import "fmt"

// region define

type Priced interface {
	Cents() int
}

type Book struct{}

func (Book) Cents() int { return 900 }

type Ticket struct{}

func (Ticket) Cents() int { return 2500 }

// endregion

// region use

func total(things []Priced) int {
	sum := 0
	for _, thing := range things {
		sum += thing.Cents()
	}
	return sum
}

// endregion

func Example() {
	// region mix
	fmt.Println(total([]Priced{Book{}, Ticket{}})) // 3400
	// endregion

	// Output: 3400
}
