package db

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/amyasnikov/ibf/internal/domain/meta"
)

func deletePreviewEntity(
	ctx context.Context,
	db *connProxy,
	entity meta.EntityType,
	query string,
	args ...any,
) (meta.DeletePreviewEntity, error) {
	links, err := deletePreviewLinks(ctx, db, query, args...)
	if err != nil {
		return meta.DeletePreviewEntity{}, err
	}
	return meta.DeletePreviewEntity{
		Entity: entity,
		Items:  links,
	}, nil
}

func appendDeletePreviewEntity(
	ctx context.Context,
	db *connProxy,
	entities *[]meta.DeletePreviewEntity,
	entity meta.EntityType,
	query string,
	args ...any,
) error {
	previewEntity, err := deletePreviewEntity(ctx, db, entity, query, args...)
	if err != nil {
		return err
	}
	if len(previewEntity.Items) == 0 {
		return nil
	}
	*entities = append(*entities, previewEntity)
	return nil
}

func deletePreviewLinks(
	ctx context.Context,
	db *connProxy,
	query string,
	args ...any,
) ([]meta.Link, error) {
	rows, err := db.getExec().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	links := []meta.Link{}
	for rows.Next() {
		var link meta.Link
		if err := rows.Scan(&link.ID, &link.Name); err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return links, nil
}

// collectLinksByID reads rows of (ID, link ID, link name) and groups the links by the ID, keeping the row order.
func collectLinksByID(rows pgx.Rows) (map[int64][]meta.Link, error) {
	var (
		id   int64
		link meta.Link
	)
	links := map[int64][]meta.Link{}
	_, err := pgx.ForEachRow(rows, []any{&id, &link.ID, &link.Name}, func() error {
		links[id] = append(links[id], link)
		return nil
	})
	return links, err
}
