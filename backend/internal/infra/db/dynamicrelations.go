package db

import (
	"context"
	"fmt"

	mapset "github.com/deckarep/golang-set/v2"
)

type dynamicRelationType string

const (
	dynamicRelationBlockTemplateBlockTemplate dynamicRelationType = "blocktemplate-blocktemplate"
	dynamicRelationBlockTemplateProviderType  dynamicRelationType = "blocktemplate-providertype"
	dynamicRelationBlockBlock                 dynamicRelationType = "block-block"
	dynamicRelationBlockProvider              dynamicRelationType = "block-provider"
)

const (
	dynamicRelationGraphBlockTemplate int32 = 1
	dynamicRelationGraphBlock         int32 = 2
)

type dynamicRelationEndpoint struct {
	blockTemplateID int64
	blockID         int64
	providerID      int64
	providerTypeID  int64
}

func dynamicBlockTemplate(id int64) dynamicRelationEndpoint {
	return dynamicRelationEndpoint{blockTemplateID: id}
}

func dynamicBlock(id int64) dynamicRelationEndpoint {
	return dynamicRelationEndpoint{blockID: id}
}

func dynamicProvider(id int64) dynamicRelationEndpoint {
	return dynamicRelationEndpoint{providerID: id}
}

func dynamicProviderType(id int64) dynamicRelationEndpoint {
	return dynamicRelationEndpoint{providerTypeID: id}
}

type dynamicRelationRow struct {
	relationType dynamicRelationType
	target       dynamicRelationEndpoint
}

func replaceDynamicRelations(
	ctx context.Context,
	db *connProxy,
	source dynamicRelationEndpoint,
	relations []dynamicRelationRow,
) error {
	where, sourceID, err := sourceWhere(source)
	if err != nil {
		return err
	}
	if _, err := db.getExec().Exec(
		ctx,
		fmt.Sprintf("DELETE FROM dynamic_relations WHERE %s", where),
		sourceID,
	); err != nil {
		return err
	}
	for _, relation := range mapset.NewSet(relations...).ToSlice() {
		if err := insertDynamicRelation(ctx, db, source, relation); err != nil {
			return err
		}
	}
	return nil
}

func sourceWhere(source dynamicRelationEndpoint) (string, int64, error) {
	switch {
	case source.blockTemplateID > 0:
		return "src_block_template_id = $1", source.blockTemplateID, nil
	case source.blockID > 0:
		return "src_block_id = $1", source.blockID, nil
	default:
		return "", 0, fmt.Errorf("dynamic relation source is required")
	}
}

func insertDynamicRelation(
	ctx context.Context,
	db *connProxy,
	source dynamicRelationEndpoint,
	relation dynamicRelationRow,
) error {
	_, err := db.getExec().Exec(
		ctx,
		`INSERT INTO dynamic_relations (
			type,
			src_block_template_id,
			src_block_id,
			dst_block_template_id,
			dst_block_id,
			dst_provider_id,
			dst_provider_type_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT DO NOTHING`,
		relation.relationType,
		int64Ptr(source.blockTemplateID),
		int64Ptr(source.blockID),
		int64Ptr(relation.target.blockTemplateID),
		int64Ptr(relation.target.blockID),
		int64Ptr(relation.target.providerID),
		int64Ptr(relation.target.providerTypeID),
	)
	return err
}

func findCircularBlockTemplateDependencies(
	ctx context.Context,
	db *connProxy,
	infraID int64,
	sourceID int64,
	targetIDs mapset.Set[int64],
) (mapset.Set[int64], error) {
	return findCircularDynamicRelations(
		ctx,
		db,
		dynamicRelationGraphBlockTemplate,
		infraID,
		sourceID,
		targetIDs,
		dynamicRelationBlockTemplateBlockTemplate,
		"src_block_template_id",
		"dst_block_template_id",
	)
}

func findCircularBlockDependencies(
	ctx context.Context,
	db *connProxy,
	tenantID int64,
	sourceID int64,
	targetIDs mapset.Set[int64],
) (mapset.Set[int64], error) {
	return findCircularDynamicRelations(
		ctx,
		db,
		dynamicRelationGraphBlock,
		tenantID,
		sourceID,
		targetIDs,
		dynamicRelationBlockBlock,
		"src_block_id",
		"dst_block_id",
	)
}

func findCircularDynamicRelations(
	ctx context.Context,
	db *connProxy,
	graphID int32,
	scopeID int64,
	sourceID int64,
	targetIDs mapset.Set[int64],
	relationType dynamicRelationType,
	sourceColumn string,
	targetColumn string,
) (mapset.Set[int64], error) {
	circularIDs := mapset.NewSet[int64]()
	if sourceID <= 0 || targetIDs == nil || targetIDs.Cardinality() == 0 {
		return circularIDs, nil
	}
	if err := lockDynamicRelationGraph(ctx, db, graphID, scopeID); err != nil {
		return circularIDs, err
	}
	rows, err := db.getExec().Query(
		ctx,
		fmt.Sprintf(
			`WITH RECURSIVE reachable(target_id, id) AS (
				SELECT proposed.target_id, proposed.target_id
				FROM unnest($1::bigint[]) AS proposed(target_id)
				UNION
				SELECT r.target_id, dr.%[2]s
				FROM reachable r
				INNER JOIN dynamic_relations dr ON dr.%[1]s = r.id
				WHERE dr.type = $2
				  AND dr.%[2]s IS NOT NULL
			)
			SELECT DISTINCT target_id
			FROM reachable
			WHERE id = $3`,
			sourceColumn,
			targetColumn,
		),
		targetIDs.ToSlice(),
		relationType,
		sourceID,
	)
	if err != nil {
		return circularIDs, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return circularIDs, err
		}
		circularIDs.Add(id)
	}
	if err := rows.Err(); err != nil {
		return circularIDs, err
	}
	return circularIDs, nil
}

func lockDynamicRelationGraph(
	ctx context.Context,
	db *connProxy,
	graphID int32,
	scopeID int64,
) error {
	_, err := db.getExec().Exec(
		ctx,
		`SELECT pg_advisory_xact_lock(
			$1::integer,
			($2::bigint % 2147483648::bigint)::integer
		)`,
		graphID,
		scopeID,
	)
	return err
}

func deleteBlockAndDynamicDependents(ctx context.Context, db *connProxy, id int64) (int64, error) {
	cmdTag, err := db.getExec().Exec(
		ctx,
		`WITH RECURSIVE dependent_blocks(id) AS (
			SELECT $1::bigint
			UNION
			SELECT dr.src_block_id
			FROM dynamic_relations dr
			INNER JOIN dependent_blocks db ON dr.dst_block_id = db.id
			WHERE dr.type = $2
			  AND dr.src_block_id IS NOT NULL
		)
		DELETE FROM blocks
		WHERE id IN (SELECT id FROM dependent_blocks)`,
		id,
		dynamicRelationBlockBlock,
	)
	if err != nil {
		return 0, err
	}
	return cmdTag.RowsAffected(), nil
}

func deleteBlocksDependingOnProvider(ctx context.Context, db *connProxy, providerID int64) error {
	_, err := db.getExec().Exec(
		ctx,
		`WITH RECURSIVE dependent_blocks(id) AS (
			SELECT dr.src_block_id
			FROM dynamic_relations dr
			WHERE dr.type = $1
			  AND dr.dst_provider_id = $2
			  AND dr.src_block_id IS NOT NULL
			UNION
			SELECT dr.src_block_id
			FROM dynamic_relations dr
			INNER JOIN dependent_blocks db ON dr.dst_block_id = db.id
			WHERE dr.type = $3
			  AND dr.src_block_id IS NOT NULL
		)
		DELETE FROM blocks
		WHERE id IN (SELECT id FROM dependent_blocks)`,
		dynamicRelationBlockProvider,
		providerID,
		dynamicRelationBlockBlock,
	)
	return err
}

func deleteBlocksDependingOnProviderTypeProviders(
	ctx context.Context,
	db *connProxy,
	providerTypeID int64,
) error {
	_, err := db.getExec().Exec(
		ctx,
		`WITH RECURSIVE dependent_blocks(id) AS (
			SELECT dr.src_block_id
			FROM dynamic_relations dr
			INNER JOIN providers p ON dr.dst_provider_id = p.id
			WHERE dr.type = $1
			  AND p.provider_type_id = $2
			  AND dr.src_block_id IS NOT NULL
			UNION
			SELECT dr.src_block_id
			FROM dynamic_relations dr
			INNER JOIN dependent_blocks db ON dr.dst_block_id = db.id
			WHERE dr.type = $3
			  AND dr.src_block_id IS NOT NULL
		)
		DELETE FROM blocks
		WHERE id IN (SELECT id FROM dependent_blocks)`,
		dynamicRelationBlockProvider,
		providerTypeID,
		dynamicRelationBlockBlock,
	)
	return err
}

func deleteBlockTemplateAndDynamicDependents(ctx context.Context, db *connProxy, id int64) (int64, error) {
	cmdTag, err := db.getExec().Exec(
		ctx,
		`WITH RECURSIVE dependent_block_templates(id) AS (
			SELECT $1::bigint
			UNION
			SELECT dr.src_block_template_id
			FROM dynamic_relations dr
			INNER JOIN dependent_block_templates dbt ON dr.dst_block_template_id = dbt.id
			WHERE dr.type = $2
			  AND dr.src_block_template_id IS NOT NULL
		)
		DELETE FROM block_templates
		WHERE id IN (SELECT id FROM dependent_block_templates)`,
		id,
		dynamicRelationBlockTemplateBlockTemplate,
	)
	if err != nil {
		return 0, err
	}
	return cmdTag.RowsAffected(), nil
}

func deleteBlockTemplatesDependingOnProviderType(
	ctx context.Context,
	db *connProxy,
	providerTypeID int64,
) error {
	_, err := db.getExec().Exec(
		ctx,
		`WITH RECURSIVE dependent_block_templates(id) AS (
			SELECT dr.src_block_template_id
			FROM dynamic_relations dr
			WHERE dr.type = $1
			  AND dr.dst_provider_type_id = $2
			  AND dr.src_block_template_id IS NOT NULL
			UNION
			SELECT dr.src_block_template_id
			FROM dynamic_relations dr
			INNER JOIN dependent_block_templates dbt ON dr.dst_block_template_id = dbt.id
			WHERE dr.type = $3
			  AND dr.src_block_template_id IS NOT NULL
		)
		DELETE FROM block_templates
		WHERE id IN (SELECT id FROM dependent_block_templates)`,
		dynamicRelationBlockTemplateProviderType,
		providerTypeID,
		dynamicRelationBlockTemplateBlockTemplate,
	)
	return err
}

func int64Ptr(v int64) *int64 {
	if v == 0 {
		return nil
	}
	return &v
}
