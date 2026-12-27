package text

import (
	"fmt"
	"regexp"
	"strings"
)

func Example_search() {
	// region search
	path := "  /users/42.json "
	path = strings.TrimSpace(path)
	fmt.Println(strings.HasPrefix(path, "/users/"))          // true
	fmt.Println(strings.HasSuffix(path, ".json"))            // true
	fmt.Println(strings.Contains(path, "42"))                // true
	fmt.Println(strings.Index(path, "42"))                   // 7, or -1
	fmt.Println(strings.TrimPrefix(path, "/users/"))         // 42.json
	fmt.Println(strings.ReplaceAll(path, "users", "people")) // /people/42.json
	fmt.Println(strings.ToUpper(path))                       // /USERS/42.JSON
	// endregion

	// Output:
	// true
	// true
	// true
	// 7
	// 42.json
	// /people/42.json
	// /USERS/42.JSON
}

func Example_split() {
	// region split
	key, value, found := strings.Cut("host=a=b", "=")
	fmt.Println(key, value, found)        // host a=b true
	fmt.Println(strings.Fields(" a  b ")) // [a b]
	for line := range strings.Lines("a\nb\n") {
		fmt.Printf("%q\n", line) // "a\n" then "b\n": keeps the line ending
	}
	fmt.Println(strings.Join([]string{"a", "b"}, ", ")) // a, b
	// endregion

	// Output:
	// host a=b true
	// [a b]
	// "a\n"
	// "b\n"
	// a, b
}

func Example_format() {
	// region format
	price, count, name := 1234.5678, 42, "Ada"
	fmt.Println(fmt.Sprintf("%.2f", price)) // 1234.57
	fmt.Println(fmt.Sprintf("%05d", count)) // 00042
	fmt.Println(fmt.Sprintf("%x", count))   // 2a
	fmt.Println(fmt.Sprintf("%-6s|", name)) // "Ada   |"
	fmt.Println(fmt.Sprintf("%6s|", name))  // "   Ada|"
	// 1,234,567 needs golang.org/x/text/message
	// endregion

	// Output:
	// 1234.57
	// 00042
	// 2a
	// Ada   |
	//    Ada|
}

type User struct {
	Name string
	Age  int
}

func Example_debug() {
	// region debug
	user := User{"Ada", 36}
	fmt.Printf("%v\n", user)      // {Ada 36}
	fmt.Printf("%+v\n", user)     // {Name:Ada Age:36}
	fmt.Printf("%#v\n", user)     // text.User{Name:"Ada", Age:36}
	fmt.Printf("%T\n", user)      // text.User
	fmt.Printf("%q\n", user.Name) // "Ada"
	// endregion

	// Output:
	// {Ada 36}
	// {Name:Ada Age:36}
	// text.User{Name:"Ada", Age:36}
	// text.User
	// "Ada"
}

// region regex
var entry = regexp.MustCompile(`([A-Z]+) id=(\d+)`)

func parse(line string) (level, id string, ok bool) {
	m := entry.FindStringSubmatch(line) // nil when nothing matches
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

var digits = regexp.MustCompile(`\d+`)

func hide(text string) string {
	return digits.ReplaceAllString(text, "#")
}

// endregion

func Example_regex() {
	fmt.Println(parse("12:00 WARN id=42"))
	fmt.Println(parse("nothing"))
	fmt.Println(hide("a1 b22"))
	// Output:
	// WARN 42 true
	//   false
	// a# b#
}
