// Package slug makes URL parts from titles.
package slug

import "strings"

// region doc

// Make turns a title into the last part of a URL.
func Make(title string) string {
	return strings.Join(strings.Fields(strings.ToLower(title)), "-")
}

// endregion
