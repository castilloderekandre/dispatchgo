package helpers

import (
	"context"

	"dispatch/queries"

	"github.com/jackc/pgx/v5/pgtype"
	// "github.com/google/id"
)

func CreateClient(ctx context.Context, query *queries.Queries, name string) (*queries.Client, error) {
	newClient, err := query.CreateClient(ctx, name)
	if err != nil {
		return nil, err
	}
	return &newClient, nil

}

func ReadClient(ctx context.Context, query *queries.Queries, id pgtype.UUID) (*queries.Client, error) {
	client, err := query.GetClient(ctx, id)
	if err != nil {
		return nil, err
	}
	return &client, nil
}

func UpdateClient(ctx context.Context, query *queries.Queries, id pgtype.UUID, name pgtype.Text) (*queries.Client, error) {
	client, err := query.UpdateClient(ctx, queries.UpdateClientParams{
		ID: id,
		Name: name,
	})
	if err != nil {
		return nil, err
	}
	return &client, nil
}

func DeleteClient(ctx context.Context, query *queries.Queries, id pgtype.UUID) (*queries.Client, error) {
	client, err := query.SoftDeleteClient(ctx, id)
	if err != nil {
		return nil, err
	}
	return &client, nil
}

func CreateLocation(ctx context.Context, query *queries.Queries, client_id pgtype.UUID, name string, address string) (*queries.Location, error) {
	newLocation, err := query.CreateLocation(ctx, queries.CreateLocationParams{
		ClientID: client_id,
		Name: name,
		Address: address,
	})
	if err != nil {
		return nil, err
	}
	return &newLocation, nil
}

func ReadLocation(ctx context.Context, query *queries.Queries, id pgtype.UUID) (*queries.Location, error) {
	location, err := query.GetLocation(ctx, id)
	if err != nil {
		return nil, err
	}
	return &location, nil
}

func UpdateLocation(ctx context.Context, query *queries.Queries, id pgtype.UUID, client_id pgtype.UUID, name pgtype.Text, address pgtype.Text) (*queries.Location, error) {
	location, err := query.UpdateLocation(ctx, queries.UpdateLocationParams{
		ID: id,	
		ClientID: client_id,
		Name: name,
		Address: address,
	})
	if err != nil {
		return nil, err
	}
	return &location, nil
}

func DeleteLocation(ctx context.Context, query *queries.Queries, id pgtype.UUID) (*queries.Location, error) {
	location, err := query.SoftDeleteLocation(ctx, id)
	if err != nil {
		return nil, err
	}
	return &location, nil
}
