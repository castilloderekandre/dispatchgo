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

func UpdateLocation(ctx context.Context, query *queries.Queries, uuid pgtype.UUID, name pgtype.Text, address pgtype.Text) (*queries.Location, error) {
	location, err := query.UpdateLocation(ctx, queries.UpdateLocationParams{
		Uuid: uuid,	
		Name: name,
		Address: address,
	})
	if err != nil {
		return nil, err
	}
	return &location, nil
}

func DeleteLocation(ctx context.Context, query *queries.Queries, uuid pgtype.UUID) error {
	err := query.DeleteLocation(ctx, uuid)
	if err != nil {
		return err
	}
	return nil
}
