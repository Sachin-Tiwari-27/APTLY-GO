package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, "postgres://aptlygo:aptlygo_dev@localhost:5432/aptlygo?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	fmt.Println("--- JOURNEYS ---")
	rows, _ := pool.Query(ctx, "SELECT id, user_id, title, status FROM journeys")
	for rows.Next() {
		var id, uid, title, status string
		rows.Scan(&id, &uid, &title, &status)
		fmt.Printf("ID: %s | UID: %s | Title: %s | Status: %s\n", id, uid, title, status)
	}

	fmt.Println("\n--- NODES COUNT ---")
    var count int
    err = pool.QueryRow(ctx, "SELECT count(*) FROM nodes").Scan(&count)
    if err != nil {
        fmt.Printf("Error counting nodes: %v\n", err)
    } else {
	    fmt.Printf("Total nodes: %d\n", count)
    }

    if count > 0 {
        fmt.Println("\n--- RECENT NODES ---")
        rows, _ = pool.Query(ctx, "SELECT id, journey_id, title FROM nodes LIMIT 5")
        for rows.Next() {
            var id, jid, title string
            rows.Scan(&id, &jid, &title)
            fmt.Printf("Node: %s | JID: %s | Title: %s\n", id, jid, title)
        }
    }
}
