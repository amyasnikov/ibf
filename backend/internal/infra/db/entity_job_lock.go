package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

func lockedByLink(lockedByJobID *int64, lockedByWorkflow *string) meta.Link {
	if lockedByJobID == nil {
		return meta.EmptyLink
	}
	name := ""
	if lockedByWorkflow != nil {
		name = *lockedByWorkflow
	}
	return meta.Link{ID: *lockedByJobID, Name: name}
}

func lockedByJobIDForUpdate(ctx context.Context, proxy *connProxy, table string, id int64) (*int64, error) {
	row := proxy.getExec().QueryRow(
		ctx,
		fmt.Sprintf("SELECT locked_by_job_id FROM %s WHERE id = $1 FOR UPDATE", table),
		id,
	)
	var lockedBy *int64
	if err := row.Scan(&lockedBy); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	return lockedBy, nil
}

func setEntityLockedByJobID(ctx context.Context, proxy *connProxy, table string, id, jobID int64) error {
	cmdTag, err := proxy.getExec().Exec(
		ctx,
		fmt.Sprintf("UPDATE %s SET locked_by_job_id = $2, updated_at = DEFAULT WHERE id = $1", table),
		id,
		jobID,
	)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func clearEntityLockedByJobID(
	ctx context.Context,
	proxy *connProxy,
	table string,
	id, jobID int64,
) (bool, error) {
	cmdTag, err := proxy.getExec().Exec(
		ctx,
		fmt.Sprintf(
			"UPDATE %s SET locked_by_job_id = NULL, updated_at = DEFAULT WHERE id = $1 AND locked_by_job_id = $2",
			table,
		),
		id,
		jobID,
	)
	if err != nil {
		return false, err
	}
	return cmdTag.RowsAffected() > 0, nil
}
