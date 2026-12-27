package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

type Account struct {
	Name  string
	Cents int64
}

func openDB(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path) // doesn't connect yet
	if err != nil {
		return nil, err
	}
	_, err = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS accounts
		(name TEXT PRIMARY KEY, cents INTEGER NOT NULL)`)
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return db, nil
}

func add(ctx context.Context, db *sql.DB, a Account) error {
	_, err := db.ExecContext(ctx,
		"INSERT INTO accounts (name, cents) VALUES (?, ?) ON CONFLICT DO NOTHING",
		a.Name, a.Cents)
	return err
}

func find(ctx context.Context, db *sql.DB, name string) (Account, bool, error) {
	var a Account
	err := db.QueryRowContext(ctx,
		"SELECT name, cents FROM accounts WHERE name = ?", name).Scan(&a.Name, &a.Cents)
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, false, nil
	}
	return a, err == nil, err
}

func listAll(ctx context.Context, db *sql.DB) ([]Account, error) {
	rows, err := db.QueryContext(ctx, "SELECT name, cents FROM accounts ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close() // gives the connection back

	var accounts []Account
	for rows.Next() {
		var a Account
		if err := rows.Scan(&a.Name, &a.Cents); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err() // the loop also ends when reading fails
}

func transfer(ctx context.Context, db *sql.DB, from, to string, cents int64) error {
	if cents <= 0 {
		return errors.New("the amount must be positive")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // does nothing after Commit

	taken, err := changed(tx.ExecContext(ctx,
		"UPDATE accounts SET cents = cents - ? WHERE name = ? AND cents >= ?",
		cents, from, cents))
	if err != nil {
		return err
	}
	if taken != 1 {
		return fmt.Errorf("%s can't pay %d cents", from, cents)
	}
	given, err := changed(tx.ExecContext(ctx,
		"UPDATE accounts SET cents = cents + ? WHERE name = ?", cents, to))
	if err != nil {
		return err
	}
	if given != 1 {
		return fmt.Errorf("no account for %s", to)
	}
	return tx.Commit()
}

func changed(result sql.Result, err error) (int64, error) {
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func run(ctx context.Context, path string) error {
	db, err := openDB(ctx, path)
	if err != nil {
		return err
	}
	defer db.Close()

	for _, a := range []Account{{"Ada", 1000}, {"Lin", 0}} {
		if err := add(ctx, db, a); err != nil {
			return err
		}
	}
	if err := transfer(ctx, db, "Ada", "Lin", 250); err != nil {
		return err
	}
	accounts, err := listAll(ctx, db)
	if err != nil {
		return err
	}
	for _, a := range accounts {
		fmt.Println(a.Name, a.Cents)
	}
	_, ok, err := find(ctx, db, "Bob")
	if err != nil {
		return err
	}
	if !ok {
		fmt.Println("Bob has no account")
	}
	return nil
}

func main() {
	if err := run(context.Background(), "bank.db"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
