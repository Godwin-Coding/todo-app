package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

/* 
A global variable holding the database connection, so every handler can use it. Same idea as tasks
A pool is a set of open connections that get reused. Opening a connection to Postgres is slow, so the pool keeps several open, and each request borrows one and hands it back when done. It also handles concurrency 
its a pointer (*) because everything should share the one pool, not copies of it.
*/
var db *pgxpool.Pool 

func connectDB(url string) error {
	// takes a connection url and returns an error: nil if its connected, and an error otherwise

	/* 
	creates the pool form connection URL
	a context carries a deadline or a cancel signal for an operation, so a slow database call can be stopped
	Background() means that "no deadline, no cancel", so it just runs in the background
	*/
	pool, err := pgxpool.New(context.Background(), url)

	if err != nil {
		// wraps the error with a short description of where it happened
		// will read like `		create pool: invalid URL 	`
		return fmt.Errorf("create pool: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		// pgxpool.New just sets things up without connecting anything yet. Ping makes a real round trip to the database, so a wrong password or a stopped Postgre fails now at startup rather than on the first request
		return fmt.Errorf("ping database: %w", err)
	}
	
	// stores the working pool in the global frame, then returns nil (no error)
	db = pool
	return nil
}
