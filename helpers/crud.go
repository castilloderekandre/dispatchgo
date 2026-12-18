package helpers

import (
	"context"

	"dispatch/queries"

	"github.com/jackc/pgx/v5/pgtype"
	// "github.com/google/uuid"
)

func CreateLocation(ctx context.Context, query *queries.Queries, name string, address string) (*queries.Location, error) {
	newLocation, err := query.CreateLocation(ctx, queries.CreateLocationParams{
		Name: name,
		Address: address,
	})
	if err != nil {
		return nil, err
	}
	return &newLocation, nil
}

func ReadLocation(ctx context.Context, query *queries.Queries, uuid pgtype.UUID) (*queries.Location, error) {
	location, err := query.GetLocation(ctx, uuid)
	if err != nil {
		return nil, err
	}
	return &location, nil
}
