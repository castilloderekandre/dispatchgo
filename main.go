package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"

	"dispatch/helpers"
	"dispatch/queries"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt)
		<-sigChan
		cancel()
	}()

	poolChan := make(chan *pgxpool.Pool)

	go run(ctx, poolChan)

	pool := <-poolChan
	defer pool.Close()

	queries := queries.New(pool)

	createFlag := flag.Bool("c", false, "Create a new location")
	readFlag := flag.Bool("r", false, "Read a location")
	id := flag.String("uuid", "", "The ID of the location")
	name := flag.String("name", "", "The name of the location")
	address := flag.String("address", "", "The address of the location")

	flag.Parse()

	switch {
		case *createFlag:
			if *name == "" {
				slog.Error("Name is required for creating location")
				os.Exit(1)
			}
			location, err := helpers.CreateLocation(ctx, queries, *name, *address)
			if err != nil {
				slog.Error("Failed to create location", "error", err)
				os.Exit(1)
			}
			helpers.PrintLocation(location)

		case *readFlag:
			if *id == "" {
				slog.Error("ID is required to find location")
				os.Exit(1)
			} else {
				var uuid pgtype.UUID
				scanErr := uuid.Scan(*id)
				if scanErr != nil {
					slog.Error("UUID Scan failed", "error", scanErr)
					os.Exit(1)
				}
				location, err := helpers.ReadLocation(ctx, queries, uuid)
				if err != nil {
					slog.Error("Failed to read location", "error", err)
					os.Exit(1)
				}
				helpers.PrintLocation(location)
			}
	}
}

func run(ctx context.Context, c chan<- *pgxpool.Pool) {
	dbConnectionString := helpers.GetDBConnectionString()

	pgxPool, err := pgxpool.New(ctx, dbConnectionString)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}

	c <- pgxPool
}
