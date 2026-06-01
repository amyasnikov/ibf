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

func int64Ptr(v int64) *int64 {
	if v == 0 {
		return nil
	}
	return &v
}
