package modeling

import "fmt"

// region model

type Item struct {
	Name     string
	Cents    int
	Quantity int
}

type Order struct {
	Items []Item
}

func (o Order) Total() int {
	total := 0
	for _, item := range o.Items {
		total += item.Cents * item.Quantity
	}
	return total
}

// endregion

// region variants

type Payment interface {
	isPayment() // unexported, so only this package can add variants
}

type Card struct{ Last4 string }
type Cash struct{}

func (Card) isPayment() {}
func (Cash) isPayment() {}

// endregion

// region reuse

type User struct {
	Name string
}

func (u User) Greeting() string {
	return "Hi, " + u.Name
}

type Admin struct {
	User  // embedded: an Admin has a User and borrows its methods
	Level int
}

// endregion

func Example() {
	order := Order{Items: []Item{{"pen", 150, 2}, {"book", 900, 1}}}
	fmt.Println(order.Total())
	for _, payment := range []Payment{Card{"4242"}, Cash{}} {
		fmt.Printf("%T\n", payment)
	}
	fmt.Println(Admin{User: User{"Ada"}, Level: 1}.Greeting())
	// Output:
	// 1200
	// modeling.Card
	// modeling.Cash
	// Hi, Ada
}
