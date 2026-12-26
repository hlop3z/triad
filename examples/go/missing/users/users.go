// Package users looks up users who may not exist.
package users

import "fmt"

type User struct {
	Name string
}

var users = map[int]User{1: {Name: "Ada"}}

func findUser(id int) (User, bool) {
	user, ok := users[id]
	return user, ok
}

func Greet(id int) {
	// region use
	user, ok := findUser(id)
	if ok {
		fmt.Println(user.Name)
	}
	// endregion
}
