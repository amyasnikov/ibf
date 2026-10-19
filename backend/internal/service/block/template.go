package block

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"

	mapset "github.com/deckarep/golang-set/v2"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	domblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/filevalidation"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
)

type BlockTemplateService struct {
	withUoW    withBlockTemplateUoW
	withUoWTX  withBlockTemplateUoW
	authorizer infraOwnerAuthorizer
}

func NewBlockTemplateService(
	withReadUoW, withWriteUoW withBlockTemplateUoW,
	authorizer infraOwnerAuthorizer,
) *BlockTemplateService {
	return &BlockTemplateService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *BlockTemplateService) List(
	ctx context.Context,
	caller user.User,
	infraID int64,
	qset repository.QueryOptionSet,
) (res service.ListContainer[BlockTemplateBrief], e error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	opts = append(opts, repository.WithInfraID(infraID))
	e = s.withUoW(ctx, func(uow BlockTemplateUoW) error {
		if err := s.authorizer.RequireAnyConsumer(
			ctx,
			uow.PermissionRepo(),
			caller,
			domaininfra.Infra{ID: infraID},
		); err != nil {
			return err
		}
		count, err := uow.BlockTemplateRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.BlockTemplateRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		res = service.NewListContainer(count, list.Page, list.PageSize, mapBlockTemplates(list.Items))
		return nil
	})
	return res, e
}

func (s *BlockTemplateService) GetByID(
	ctx context.Context,
	caller user.User,
	id int64,
) (res BlockTemplate, e error) {
	e = s.withUoW(ctx, func(uow BlockTemplateUoW) error {
		item, err := uow.BlockTemplateRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireAnyConsumer(
			ctx,
			uow.PermissionRepo(),
			caller,
			item.Obj,
		); err != nil {
			return err
		}
		res = mapBlockTemplate(item)
		return nil
	})
	return res, e
}

func (s *BlockTemplateService) Create(
	ctx context.Context,
	caller user.User,
	infraID int64,
	request BlockTemplateCreateRequest,
) (res BlockTemplateCreateResponse, e error) {
	e = s.withUoWTX(ctx, func(uow BlockTemplateUoW) error {
		if err := s.authorizer.RequireOwner(
			ctx,
			uow.PermissionRepo(),
			caller,
			domaininfra.Infra{ID: infraID},
		); err != nil {
			return err
		}
		t, err := s.templateFromCreateRequest(ctx, uow, request)
		if err != nil {
			return err
		}
		if err := s.validateDataSourceOwners(ctx, uow, infraID, t); err != nil {
			return err
		}
		if err := s.validate(ctx, uow, infraID, t); err != nil {
			return err
		}
		if err := uow.InfraRepo().LockForUpdate(ctx, infraID); err != nil {
			return err
		}
		item, err := uow.BlockTemplateRepo().Create(ctx, infraID, t)
		if err != nil {
			return err
		}
		if err := uow.InfraRepo().ApplyDataSourceRefCountDelta(
			ctx, infraID, nil, t.DataSourceRefs(),
		); err != nil {
			return err
		}
		res = BlockTemplateCreateResponse{
			ID:   item.Obj.ID,
			Name: item.Obj.Name,
		}
		changes, err := domainaudit.BuildChanges(meta.EntityTypeBlockTemplate, item.Obj.ID, nil, item.Obj)
		if err != nil {
			return err
		}
		return recordTemplateAudit(ctx, uow, caller, infraID, item.Obj, domainaudit.ActionCreate, domainaudit.Diff{
			Changes: changes,
		})
	})
	return res, e
}

func (s *BlockTemplateService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request BlockTemplateUpdateRequest,
) error {
	return s.withUoWTX(ctx, func(uow BlockTemplateUoW) error {
		item, err := uow.BlockTemplateRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(
			ctx,
			uow.PermissionRepo(),
			caller,
			item.Obj,
		); err != nil {
			return err
		}

		t := item.Obj
		infraID := item.GetLink("Infra").ID
		if err := s.updateTemplate(ctx, uow, infraID, &t, request); err != nil {
			return err
		}
		auditChanges, err := domainaudit.BuildChanges(meta.EntityTypeBlockTemplate, t.ID, item.Obj, t)
		if err != nil {
			return err
		}
		return recordTemplateAudit(ctx, uow, caller, infraID, t, domainaudit.ActionUpdate, domainaudit.Diff{
			Changes: auditChanges,
		})
	})
}

func (s *BlockTemplateService) updateTemplate(
	ctx context.Context, uow BlockTemplateUoW, infraID int64, t *domblock.BlockTemplate,
	request BlockTemplateUpdateRequest,
) error {
	oldRefs := t.DataSourceRefs()
	changes := []repository.BlockTemplateField{}
	if request.Name != nil && *request.Name != t.Name {
		t.Name = *request.Name
		changes = append(changes, repository.BlockTemplateFieldName)
	}
	if request.FormFields != nil && !reflect.DeepEqual(*request.FormFields, t.FormFields) {
		t.FormFields = *request.FormFields
		changes = append(changes, repository.BlockTemplateFieldFormFields)
	}
	if err := s.applyIaCUpdate(ctx, uow, t, request.IaC, &changes); err != nil {
		return err
	}
	if err := s.applyValidatorUpdate(ctx, uow, t, request, &changes); err != nil {
		return err
	}
	if len(changes) == 0 {
		return meta.NewEntityValErrorGeneral("BlockTemplate", "no changes to update")
	}
	if infraID == 0 {
		return meta.NewEntityValErrorGeneral("BlockTemplate", "infra not found")
	}
	if err := s.validateDataSourceOwners(ctx, uow, infraID, *t); err != nil {
		return err
	}
	if err := s.validate(ctx, uow, infraID, *t); err != nil {
		return err
	}
	if err := uow.InfraRepo().LockForUpdate(ctx, infraID); err != nil {
		return err
	}
	if err := uow.BlockTemplateRepo().Update(ctx, infraID, *t, changes...); err != nil {
		return err
	}
	return uow.InfraRepo().ApplyDataSourceRefCountDelta(ctx, infraID, oldRefs, t.DataSourceRefs())
}

func (s *BlockTemplateService) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow BlockTemplateUoW) error {
		item, err := uow.BlockTemplateRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(
			ctx,
			uow.PermissionRepo(),
			caller,
			item.Obj,
		); err != nil {
			return err
		}
		infraID := item.GetLink("Infra").ID
		oldRefs := item.Obj.DataSourceRefs()
		if err := uow.InfraRepo().LockForUpdate(ctx, infraID); err != nil {
			return err
		}
		changes, err := domainaudit.BuildChanges(meta.EntityTypeBlockTemplate, item.Obj.ID, item.Obj, nil)
		if err != nil {
			return err
		}
		preview, err := s.deletePreview(ctx, uow, item.Obj)
		if err != nil {
			return err
		}
		changes = append(changes, domainaudit.ChangesFromDeletePreview(preview)...)
		if err := recordTemplateAudit(ctx, uow, caller, infraID, item.Obj, domainaudit.ActionDelete, domainaudit.Diff{
			Changes: changes,
		}); err != nil {
			return err
		}
		if err := uow.BlockTemplateRepo().Delete(ctx, id); err != nil {
			return err
		}
		return uow.InfraRepo().ApplyDataSourceRefCountDelta(ctx, infraID, oldRefs, nil)
	})
}

func (s *BlockTemplateService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	e = s.withUoW(ctx, func(uow BlockTemplateUoW) error {
		item, err := uow.BlockTemplateRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(
			ctx,
			uow.PermissionRepo(),
			caller,
			item.Obj,
		); err != nil {
			return err
		}
		res, err = s.deletePreview(ctx, uow, item.Obj)
		return err
	})
	return res, e
}

func (s *BlockTemplateService) deletePreview(
	ctx context.Context,
	uow BlockTemplateUoW,
	t domblock.BlockTemplate,
) (meta.DeletePreview, error) {
	impact, err := uow.BlockTemplateRepo().GetDeletePreview(ctx, t.ID)
	if err != nil {
		return meta.DeletePreview{}, err
	}
	return meta.NewDeletePreview(
		meta.DeletePreviewTarget{Entity: meta.EntityTypeBlockTemplate, ID: t.ID, Name: t.Name},
		impact,
	), nil
}

func (s *BlockTemplateService) validate(
	ctx context.Context,
	uow BlockTemplateUoW,
	infraID int64,
	t domblock.BlockTemplate,
) error {
	if err := t.Validate(); err != nil {
		return err
	}
	schemaErrors := []meta.SchemaError{}
	fillErrors := func(ids mapset.Set[int64], entity string, parentEntity string, parentID int64) {
		missing := ids.ToSlice()
		slices.Sort(missing)
		schemaErrors = append(schemaErrors, meta.NewSchemaError(
			fmt.Sprintf("%s not found under the parent %s (%d): %v", entity, parentEntity, parentID, missing),
		))
	}
	providerTypeIDs := mapset.NewSet[int64]()
	blockTemplateIDs := mapset.NewSet[int64]()
	for field := range t.GetRelationFields() {
		switch field.GetType() {
		case domblock.FieldTypeProvider:
			providerTypeIDs.Add(field.GetRelationID())
		case domblock.FieldTypeBlock:
			blockTemplateIDs.Add(field.GetRelationID())
		}
	}
	if providerTypeIDs.Cardinality() > 0 {
		existingProviderTypeIDs, err := uow.ProviderTypeRepo().Exist(
			ctx,
			providerTypeIDs,
			repository.WithInfraID(infraID),
		)
		if err != nil {
			return err
		}
		if missing := providerTypeIDs.Difference(existingProviderTypeIDs); missing.Cardinality() > 0 {
			fillErrors(missing, "provider types", "infra", infraID)
		}
	}
	if blockTemplateIDs.Cardinality() > 0 {
		existingBlockTemplateIDs, err := uow.BlockTemplateRepo().Exist(
			ctx,
			blockTemplateIDs,
			repository.WithInfraID(infraID),
		)
		if err != nil {
			return err
		}
		if missing := blockTemplateIDs.Difference(existingBlockTemplateIDs); missing.Cardinality() > 0 {
			fillErrors(missing, "block templates", "infra", infraID)
		}
	}
	if len(schemaErrors) > 0 {
		return meta.NewFieldSchemaError("form_fields", schemaErrors).AsValidationError("BlockTemplate")
	}
	return s.checkCircularDependencies(ctx, uow, infraID, t, blockTemplateIDs)
}

func (s *BlockTemplateService) checkCircularDependencies(
	ctx context.Context,
	uow BlockTemplateUoW,
	infraID int64,
	t domblock.BlockTemplate,
	blockTemplateIDs mapset.Set[int64],
) error {
	if t.ID <= 0 || blockTemplateIDs.Cardinality() == 0 {
		return nil
	}
	circularIDs, err := uow.BlockTemplateRepo().FindCircularDependencies(
		ctx,
		infraID,
		t.ID,
		blockTemplateIDs,
	)
	if err != nil {
		return err
	}
	if circularIDs.Cardinality() == 0 {
		return nil
	}
	ids := circularIDs.ToSlice()
	slices.Sort(ids)
	return meta.NewFieldSchemaError("form_fields", []meta.SchemaError{
		meta.NewSchemaError(fmt.Sprintf("circular dependency detected through block templates: %v", ids)),
	}).AsValidationError("BlockTemplate")
}

func (s *BlockTemplateService) validateDataSourceOwners(
	ctx context.Context,
	uow BlockTemplateUoW,
	infraID int64,
	t domblock.BlockTemplate,
) error {
	infraTeamID, err := uow.PermissionRepo().GetOwnerTeamID(ctx, meta.EntityTypeInfra, infraID)
	if err != nil {
		return err
	}
	if err := validateDataSourceOwner(
		ctx,
		uow,
		infraTeamID,
		t.Module.Source.ID,
		"iac.data_source",
	); err != nil {
		return err
	}
	if t.Validator == nil {
		return nil
	}
	return validateDataSourceOwner(
		ctx,
		uow,
		infraTeamID,
		t.Validator.GetDataSource().ID,
		"validator.data_source",
	)
}

func validateDataSourceOwner(
	ctx context.Context,
	uow BlockTemplateUoW,
	infraTeamID int64,
	dataSourceID int64,
	fieldName string,
) error {
	dataSourceTeamID, err := uow.PermissionRepo().GetOwnerTeamID(
		ctx,
		meta.EntityTypeDataSource,
		dataSourceID,
	)
	if err != nil {
		return err
	}
	if dataSourceTeamID != infraTeamID {
		return meta.NewEntityValErrorField(
			"BlockTemplate",
			fieldName,
			"data source does not belong to infra owner team",
		)
	}
	return nil
}

func (s *BlockTemplateService) templateFromCreateRequest(
	ctx context.Context,
	uow BlockTemplateUoW,
	request BlockTemplateCreateRequest,
) (domblock.BlockTemplate, error) {
	module, err := s.moduleFromCreateRequest(ctx, uow, request.IaC)
	if err != nil {
		return domblock.BlockTemplate{}, err
	}
	var validator domblock.Validator
	if request.Validator != nil {
		validator, err = s.buildValidator(
			ctx,
			uow,
			request.Validator.Type,
			request.Validator.DataSourceID,
			request.Validator.Path,
			request.Validator.UserContext,
		)
		if err != nil {
			return domblock.BlockTemplate{}, err
		}
	}
	return domblock.BlockTemplate{
		Name:       request.Name,
		FormFields: request.FormFields,
		Module:     module,
		Validator:  validator,
	}, nil
}

func (s *BlockTemplateService) moduleFromCreateRequest(
	ctx context.Context,
	uow BlockTemplateUoW,
	request IaCCreateRequest,
) (domblock.IaCModule, error) {
	source, err := uow.DataSourceRepo().GetByID(ctx, request.DataSourceID)
	if err != nil {
		return domblock.IaCModule{}, err
	}
	return domblock.IaCModule{
		Path:   request.Path,
		Source: source.Obj,
	}, nil
}

func (s *BlockTemplateService) applyIaCUpdate(
	ctx context.Context,
	uow BlockTemplateUoW,
	t *domblock.BlockTemplate,
	request *IaCUpdateRequest,
	changes *[]repository.BlockTemplateField,
) error {
	if request == nil {
		return nil
	}
	if request.DataSourceID != nil {
		if *request.DataSourceID != t.Module.Source.ID {
			source, err := uow.DataSourceRepo().GetByID(ctx, *request.DataSourceID)
			if err != nil {
				return err
			}
			t.Module.Source = source.Obj
			*changes = append(*changes, repository.BlockTemplateFieldIaCDataSource)
		}
	}
	if request.Path != nil && *request.Path != t.Module.Path {
		t.Module.Path = *request.Path
		*changes = append(*changes, repository.BlockTemplateFieldIaCPath)
	}
	return nil
}

func (s *BlockTemplateService) applyValidatorUpdate(
	ctx context.Context,
	uow BlockTemplateUoW,
	t *domblock.BlockTemplate,
	request BlockTemplateUpdateRequest,
	changes *[]repository.BlockTemplateField,
) error {
	if !request.ValidatorIsSet() {
		return nil
	}
	if request.Validator == nil {
		if t.Validator != nil {
			t.Validator = nil
			*changes = append(*changes, validatorUpdateFields()...)
		}
		return nil
	}
	validator, err := s.buildValidator(
		ctx,
		uow,
		request.Validator.Type,
		request.Validator.DataSourceID,
		request.Validator.Path,
		request.Validator.UserContext,
	)
	if err != nil {
		return err
	}
	if validatorMatches(t.Validator, validator) {
		return nil
	}
	t.Validator = validator
	*changes = append(*changes, validatorUpdateFields()...)
	return nil
}

func validatorUpdateFields() []repository.BlockTemplateField {
	return []repository.BlockTemplateField{
		repository.BlockTemplateFieldValidatorType,
		repository.BlockTemplateFieldValidatorDataSource,
		repository.BlockTemplateFieldValidatorPath,
		repository.BlockTemplateFieldValidatorContext,
	}
}

func (s *BlockTemplateService) buildValidator(
	ctx context.Context,
	uow BlockTemplateUoW,
	vType string,
	dataSourceID int64,
	path string,
	validatorContext map[string]any,
) (domblock.Validator, error) {
	if vType == "" {
		return nil, meta.NewEntityValErrorField("BlockTemplate", "validator.type", "field is required")
	}
	if path == "" {
		return nil, meta.NewEntityValErrorField("BlockTemplate", "validator.path", "field is required")
	}
	source, err := uow.DataSourceRepo().GetByID(ctx, dataSourceID)
	if err != nil {
		return nil, err
	}
	fileMeta, err := uow.DataFileRepo().GetByDataSourceAndPath(ctx, dataSourceID, path)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, meta.NewEntityValErrorField("BlockTemplate", "validator.path", "data file not found")
	}
	if err != nil {
		return nil, err
	}
	validator, err := filevalidation.NewFileValidator(
		filevalidation.ValidatorType(vType),
		source.Obj.AsLink(),
		fileMeta.Obj.Path,
		fileMeta.Obj.Data,
		filevalidation.ValidationContext{UserContext: validatorContext},
	)
	if err != nil {
		return nil, meta.NewEntityValErrorField("BlockTemplate", "validator.type", err.Error())
	}
	return validator, nil
}

func validatorMatches(
	current domblock.Validator,
	next domblock.Validator,
) bool {
	if current == nil || next == nil {
		return current == nil && next == nil
	}
	return current.GetType() == next.GetType() &&
		current.GetDataSource().ID == next.GetDataSource().ID &&
		current.GetPath() == next.GetPath() &&
		reflect.DeepEqual(current.GetContext().UserContext, next.GetContext().UserContext)
}

func mapBlockTemplates(items []meta.WithMeta[domblock.BlockTemplate]) []BlockTemplateBrief {
	res := make([]BlockTemplateBrief, 0, len(items))
	for _, item := range items {
		res = append(res, mapBlockTemplateBrief(item))
	}
	return res
}

func mapBlockTemplateBrief(item meta.WithMeta[domblock.BlockTemplate]) BlockTemplateBrief {
	return BlockTemplateBrief{
		ID:             item.Obj.ID,
		Name:           item.Obj.Name,
		Infra:          item.GetLink("Infra"),
		FormFieldCount: item.GetRelatedCounter("FormFields"),
		Validator:      mapValidatorBrief(item.Obj.Validator),
		IaC: IaC{
			DataSource: item.Obj.Module.Source.AsLink(),
			Path:       item.Obj.Module.Path,
		},
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
}

func mapBlockTemplate(item meta.WithMeta[domblock.BlockTemplate]) BlockTemplate {
	return BlockTemplate{
		ID:             item.Obj.ID,
		Name:           item.Obj.Name,
		Infra:          item.GetLink("Infra"),
		FormFields:     item.Obj.FormFields,
		FormFieldCount: item.GetRelatedCounter("FormFields"),
		Validator:      mapValidator(item.Obj.Validator),
		IaC: IaC{
			DataSource: item.Obj.Module.Source.AsLink(),
			Path:       item.Obj.Module.Path,
		},
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
}

func mapValidatorBrief(validator domblock.Validator) *ValidatorBrief {
	if validator == nil {
		return nil
	}
	return &ValidatorBrief{
		Type:       string(validator.GetType()),
		DataSource: validator.GetDataSource(),
		Path:       validator.GetPath(),
	}
}

func mapValidator(validator domblock.Validator) *Validator {
	if validator == nil {
		return nil
	}
	res := &Validator{
		Type:        string(validator.GetType()),
		DataSource:  validator.GetDataSource(),
		Path:        validator.GetPath(),
		UserContext: validator.GetContext().UserContext,
	}
	if warning := validator.Warning(); warning != nil {
		res.Error = warning.Error()
	}
	return res
}
