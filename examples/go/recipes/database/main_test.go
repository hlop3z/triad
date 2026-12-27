package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestDatabase(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "bank.db")
	if err := run(ctx, path); err != nil {
		t.Fatal(err)
	}
	db, err := openDB(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if a, ok, err := find(ctx, db, "Lin"); a.Cents != 250 || !ok || err != nil {
		t.Errorf("got %v, %v, %v", a, ok, err)
	}
	if _, ok, err := find(ctx, db, "x' OR '1'='1"); ok || err != nil {
		t.Errorf("found a missing account: %v, %v", ok, err)
	}
	for _, bad := range []struct {
		from, to string
		cents    int64
	}{{"Ada", "Lin", 9999}, {"Ada", "Bob", 1}, {"Bob", "Ada", 1}, {"Ada", "Lin", -1}} {
		if transfer(ctx, db, bad.from, bad.to, bad.cents) == nil {
			t.Errorf("%v should fail", bad)
		}
	}
	// Failed transfers changed nothing.
	got, err := listAll(ctx, db)
	if want := []Account{{"Ada", 750}, {"Lin", 250}}; !slices.Equal(got, want) || err != nil {
		t.Errorf("got %v, %v", got, err)
	}
}
