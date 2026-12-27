package numbers

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/shopspring/decimal"
)

// region overflow
func add(a, b int64) (sum int64, ok bool) {
	sum = a + b // wraps around without an error
	return sum, (sum > a) == (b > 0)
}

// endregion

func TestAdd(t *testing.T) {
	const big, small = math.MaxInt64, math.MinInt64
	for _, c := range []struct {
		a, b int64
		ok   bool
	}{{big, 1, false}, {small, -1, false}, {big, 0, true}, {small, 0, true}, {1, 2, true}, {big, small, true}, {5, -5, true}} {
		if _, ok := add(c.a, c.b); ok != c.ok {
			t.Errorf("add(%d, %d): ok = %v", c.a, c.b, ok)
		}
	}
	if sum, _ := add(big, 1); sum != small {
		t.Error("should wrap")
	}
}

func Example_narrow() {
	// region narrow
	n := 300
	fmt.Println(uint8(n)) // 44: the extra bits are dropped

	if n < 0 || n > math.MaxUint8 {
		fmt.Println("too big") // so check the range yourself
	}
	// endregion

	// Output:
	// 44
	// too big
}

func Example_floats() {
	// region floats
	a, b := 0.1, 0.2
	total := a + b
	fmt.Println(total == 0.3)               // false
	fmt.Println(math.Abs(total-0.3) < 1e-9) // true
	// endregion
	fmt.Println(0.1+0.2 == 0.3)

	// Output:
	// false
	// true
	// true
}

// region cents

// split divides a bill without losing a cent.
func split(cents, people int64) []int64 {
	shares := make([]int64, people)
	for i := range shares {
		shares[i] = cents / people
		if int64(i) < cents%people {
			shares[i]++
		}
	}
	return shares
}

// endregion

func TestSplit(t *testing.T) {
	if got := split(1000, 3); !slices.Equal(got, []int64{334, 333, 333}) {
		t.Error(got)
	}
}

func Example_decimal() {
	// region decimal
	price := decimal.RequireFromString("19.99") // panics on bad text
	rate := decimal.RequireFromString("0.0825")
	tax := price.Mul(rate).Round(2)
	fmt.Println(tax)            // 1.65
	fmt.Println(price.Add(tax)) // 21.64
	// endregion

	// Output:
	// 1.65
	// 21.64
}

func Example_rounding() {
	fmt.Println(math.Round(2.5), math.Round(-2.5), math.RoundToEven(2.5))
	x := -2.9
	fmt.Println(int(x))
	// Output:
	// 3 -3 2
	// -2
}

func Example_ids() {
	// region ids
	type Order struct {
		ID int64 `json:"id,string"`
	}
	text, err := json.Marshal(Order{9007199254740993})
	fmt.Println(string(text), err) // {"id":"9007199254740993"} <nil>
	// endregion

	// Output: {"id":"9007199254740993"} <nil>
}

func TestAnyLosesDigits(t *testing.T) {
	const text = `{"id": 9007199254740993}`
	var loose map[string]any
	if err := json.Unmarshal([]byte(text), &loose); err != nil {
		t.Fatal(err)
	}
	if loose["id"] != float64(9007199254740992) {
		t.Error(loose)
	}
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	if err := dec.Decode(&loose); err != nil || loose["id"] != json.Number("9007199254740993") {
		t.Error(loose, err)
	}
}
