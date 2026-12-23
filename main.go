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
	updateFlag := flag.Bool("u", false, "Update a location")
	deleteFlag := flag.Bool("d", false, "Delete a location")
	id_string := flag.String("id", "", "The ID of the location")
	client_id_string := flag.String("client_id", "", "The client ID of the location")
	name := flag.String("name", "", "The name of the location")
	address := flag.String("address", "", "The address of the location")

	flag.Parse()

	switch {
		case *createFlag:
			if *name == "" {
				slog.Error("Name is required for creating location")
				os.Exit(1)
			}

			client_id_uuid, scanErr := scanToUUID(*client_id_string)
			if scanErr != nil {
				slog.Error("UUID Scan failed", "error", scanErr)
				os.Exit(1)
			}

			location, err := helpers.CreateLocation(ctx, queries, client_id_uuid, *name, *address)
			if err != nil {
				slog.Error("Failed to create location", "error", err)
				os.Exit(1)
			}
			helpers.PrintLocation(location)

		case *readFlag:
			if *id_string == "" {
				slog.Error("ID is required to find location")
				os.Exit(1)
			} else {
				id_uuid, scanErr := scanToUUID(*id_string)

				if scanErr != nil {
					slog.Error("UUID Scan failed", "error", scanErr)
					os.Exit(1)
				}

				location, err := helpers.ReadLocation(ctx, queries, id_uuid)
				if err != nil {
					slog.Error("Failed to read location", "error", err)
					os.Exit(1)
				}
				helpers.PrintLocation(location)
			}

		case *updateFlag:
			if *id_string == "" {
				slog.Error("ID is needed to update location")
				os.Exit(1)
			}

			id_uuid, scanErr := scanToUUID(*id_string)

			if scanErr != nil {
				slog.Error("Location UUID Scan failed", "error", scanErr)
				os.Exit(1)
			}

			client_id_uuid, scanErr := scanToUUID(*client_id_string)

			if scanErr != nil {
				slog.Error("Client UUID Scan failed", "error", scanErr)
				os.Exit(1)
			}

			location, err := helpers.UpdateLocation(ctx, queries, id_uuid, client_id_uuid, unsetText(*name), unsetText(*address))
			if err != nil {
				slog.Error("Failed to update location", "error", err)
				os.Exit(1)
			}
			helpers.PrintLocation(location)

		case *deleteFlag:
			if *id_string == "" {
				slog.Error("ID is needed to delete location")
				os.Exit(1)
			}

			id_uuid, scanErr := scanToUUID(*id_string)

			if scanErr != nil {
				slog.Error("UUID Scan failed", "error", scanErr)
				os.Exit(1)
			}
			location, err := helpers.DeleteLocation(ctx, queries, id_uuid)
			if err != nil {
				slog.Error("Failed to delete location", "error", err)
				os.Exit(1)
			}
			helpers.PrintLocation(location)
	}
}

func unsetText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{ String: s, Valid: false }
	}

	return pgtype.Text{ String: s, Valid: true }
}

func scanToUUID(s string) (pgtype.UUID, error) {
	var id_uuid pgtype.UUID
	err := id_uuid.Scan(s)

	return id_uuid, err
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
