package think

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"golang.org/x/sync/errgroup"
)

// region fail

func parsePort(text string) (int, error) {
	port, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("parse port: %w", err)
	}
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("port %d is out of range", port)
	}
	return port, nil
}

// endregion

// region behavior

type Notifier interface {
	Send(text string) string
}

type Email struct{} // never mentions Notifier

func (Email) Send(text string) string {
	return "email: " + text
}

func alert(n Notifier) string {
	return n.Send("disk full")
}

// endregion

// region change

type Post struct {
	Tags []string
}

func addTag(post *Post, tag string) { // called as addTag(&post, "go")
	post.Tags = append(post.Tags, tag)
}

// endregion

func fetchUser(context.Context) (string, error) { return "Ada", nil }
func fetchOrders(context.Context) (int, error)  { return 3, nil }

// region together

func load(ctx context.Context) (user string, orders int, err error) {
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) { user, err = fetchUser(ctx); return err })
	g.Go(func() (err error) { orders, err = fetchOrders(ctx); return err })
	err = g.Wait()
	return user, orders, err
}

// endregion

// region cleanup

func firstLine(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close() // runs when firstLine returns

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	return scanner.Text(), scanner.Err()
}

// endregion

func TestThink(t *testing.T) {
	if port, err := parsePort("80"); port != 80 || err != nil {
		t.Error(port, err)
	}
	for _, bad := range []string{"x", "0", "65536"} {
		if _, err := parsePort(bad); err == nil {
			t.Errorf("parsePort(%q) should fail", bad)
		}
	}
	if got := alert(Email{}); got != "email: disk full" {
		t.Error(got)
	}
	var post Post
	addTag(&post, "go")
	if len(post.Tags) != 1 {
		t.Error(post)
	}
	if user, orders, err := load(t.Context()); user != "Ada" || orders != 3 || err != nil {
		t.Error(user, orders, err)
	}
	path := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(path, []byte("one\ntwo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if line, err := firstLine(path); line != "one" || err != nil {
		t.Error(line, err)
	}
}
