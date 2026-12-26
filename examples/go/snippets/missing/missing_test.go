package missing

import "fmt"

func Example_default() {
	settings := map[string]int{"retries": 0}
	// region default
	retries, ok := settings["retries"] // 0, true: the key exists
	if !ok {
		retries = 3
	}
	timeout := settings["timeout"] // 0: missing, and nothing tells you
	// endregion
	fmt.Println(retries, timeout)
	// Output: 0 0
}

// region field

type User struct {
	Name     string
	Nickname *string // nil means not set; "" means set to empty
}

func displayName(u User) string {
	if u.Nickname == nil {
		return u.Name
	}
	return *u.Nickname
}

// endregion

func Example_field() {
	fmt.Println(displayName(User{Name: "Ada"}))
	fmt.Println(displayName(User{Name: "Ada", Nickname: new("Countess")}))
	// Output:
	// Ada
	// Countess
}
