package db

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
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
