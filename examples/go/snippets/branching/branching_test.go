package branching

import (
	"fmt"
	"strings"
)

// region types

type Payment interface{ isPayment() }

type Card struct{ Last4 string }

type Transfer struct {
	Bank string
	Days int
}

func (Card) isPayment()     {}
func (Transfer) isPayment() {}

func describe(payment Payment) string {
	switch p := payment.(type) {
	case Card:
		return "card ending " + p.Last4
	case Transfer:
		if p.Days > 1 {
			return fmt.Sprintf("%s, arrives in %d days", p.Bank, p.Days)
		}
		return p.Bank + ", arrives tomorrow"
	default: // needed: the compiler doesn't know the full list
		panic(fmt.Sprintf("unexpected payment type %T", p))
	}
}

// endregion

// region command

func run(text string) string {
	args := strings.Fields(text)
	switch {
	case len(args) == 1 && args[0] == "quit":
		return "bye"
	case len(args) == 3 && args[0] == "move":
		return fmt.Sprintf("to %s,%s", args[1], args[2])
	default:
		return "unknown command"
	}
}

// endregion

func Example() {
	fmt.Println(describe(Card{"4242"}))
	fmt.Println(describe(Transfer{"ACME", 3}))
	fmt.Println(describe(Transfer{"ACME", 1}))
	fmt.Println(run("quit"))
	fmt.Println(run("move 3 4"))
	fmt.Println(run("move 3"))
	// Output:
	// card ending 4242
	// ACME, arrives in 3 days
	// ACME, arrives tomorrow
	// bye
	// to 3,4
	// unknown command
}
