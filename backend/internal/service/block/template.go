package block

import (
	"context"
	"fmt"
	"reflect"
	"slices"

	mapset "github.com/deckarep/golang-set/v2"

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/datasource"
	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type BlockTemplateService struct {
	withUoW    WithBlockTemplateUoW
	withUoWTX  WithBlockTemplateUoW
	authorizer InfraOwnerAuthorizer
}

func NewBlockTemplateService(
	withReadUoW, withWriteUoW WithBlockTemplateUoW,
	authorizer InfraOwnerAuthorizer,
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
	opts ...repository.QueryOption,
) (res service.ListContainer[BlockTemplate], e error) {
	allopts := append([]repository.QueryOption{repository.WithInfraID(infraID)}, opts...)
	e = s.withUoW(ctx, func(uow BlockTemplateUoW) error {
		if err := s.authorizer.RequireAnyGrantee(
			ctx,
			uow.PermissionRepo(),
			caller,
			domaininfra.Infra{ID: infraID},
		); err != nil {
			return err
		}
		count, err := uow.BlockTemplateRepo().Count(ctx, allopts...)
		if err != nil {
			return err
		}
		list, err := uow.BlockTemplateRepo().GetList(ctx, allopts...)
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
		if err := s.authorizer.RequireAnyGrantee(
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
		if err := s.validate(ctx, uow, t); err != nil {
			return err
		}
		item, err := uow.BlockTemplateRepo().Create(ctx, infraID, t)
		if err != nil {
			return err
		}
		res = BlockTemplateCreateResponse{
			ID:   item.Obj.ID,
			Name: item.Obj.Name,
		}
		return nil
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
		changes := false
		if request.Name != nil && *request.Name != t.Name {
			t.Name = *request.Name
			changes = true
		}
		if request.FormFields != nil && !reflect.DeepEqual(request.FormFields, t.FormFields) {
			t.FormFields = request.FormFields
			changes = true
		}
		if err := s.applyIaCUpdate(ctx, uow, &t, request.IaC, &changes); err != nil {
			return err
		}
		if err := s.applyValidatorUpdate(ctx, uow, &t, request, &changes); err != nil {
			return err
		}
		if !changes {
			return meta.NewEntityValErrorGeneral("BlockTemplate", "no changes to update")
		}
		if err := s.validate(ctx, uow, t); err != nil {
			return err
		}
		infraID := item.GetLink("Infra").ID
		if infraID == 0 {
			return meta.NewEntityValErrorGeneral("BlockTemplate", "infra not found")
		}
		return uow.BlockTemplateRepo().Update(ctx, infraID, t)
	})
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
		return uow.BlockTemplateRepo().Delete(ctx, id)
	})
}

func (s *BlockTemplateService) validate(
	ctx context.Context,
	uow BlockTemplateUoW,
	t domblock.BlockTemplate,
) error {
	if err := t.Validate(); err != nil {
		return err
	}
	schemaErrors := []meta.SchemaError{}
	fillErrors := func(ids mapset.Set[int64], entity string) {
		missing := ids.ToSlice()
		slices.Sort(missing)
		schemaErrors = append(schemaErrors, meta.SchemaError{
			Message: fmt.Sprintf("the following %s do not exist: %v", entity, missing),
			Path:    "$",
		})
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
		existingProviderTypeIDs, err := uow.ProviderTypeRepo().Exist(ctx, providerTypeIDs)
		if err != nil {
			return err
		}
		if missing := providerTypeIDs.Difference(existingProviderTypeIDs); missing.Cardinality() > 0 {
			fillErrors(missing, "provider types")
		}
	}
	if blockTemplateIDs.Cardinality() > 0 {
		existingBlockTemplateIDs, err := uow.BlockTemplateRepo().Exist(ctx, blockTemplateIDs)
		if err != nil {
			return err
		}
		if missing := blockTemplateIDs.Difference(existingBlockTemplateIDs); missing.Cardinality() > 0 {
			fillErrors(missing, "block templates")
		}
	}
	if len(schemaErrors) > 0 {
		return meta.NewFieldSchemaError("form_fields", schemaErrors)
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
	var validator *domblock.Validator
	if request.Validator != nil {
		validator, err = s.buildValidator(
			ctx,
			uow,
			request.Validator.Type,
			&request.Validator.FileID,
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
	source, err := s.dataSourceByID(ctx, uow, request.DataSourceID)
	if err != nil {
		return domblock.IaCModule{}, err
	}
	return domblock.IaCModule{
		Path:   request.Path,
		Source: source,
	}, nil
}

func (s *BlockTemplateService) applyIaCUpdate(
	ctx context.Context,
	uow BlockTemplateUoW,
	t *domblock.BlockTemplate,
	request *IaCUpdateRequest,
	changes *bool,
) error {
	if request == nil {
		return nil
	}
	if request.DataSourceID != nil {
		if *request.DataSourceID != t.Module.Source.ID {
			source, err := s.dataSourceByID(ctx, uow, *request.DataSourceID)
			if err != nil {
				return err
			}
			t.Module.Source = source
			*changes = true
		}
	}
	if request.Path != nil && *request.Path != t.Module.Path {
		t.Module.Path = *request.Path
		*changes = true
	}
	return nil
}

func (s *BlockTemplateService) applyValidatorUpdate(
	ctx context.Context,
	uow BlockTemplateUoW,
	t *domblock.BlockTemplate,
	request BlockTemplateUpdateRequest,
	changes *bool,
) error {
	if !request.ValidatorIsSet() {
		return nil
	}
	if request.Validator == nil {
		if t.Validator != nil {
			t.Validator = nil
			*changes = true
		}
		return nil
	}
	if validatorMatches(
		t.Validator,
		request.Validator.Type,
		&request.Validator.FileID,
		request.Validator.UserContext,
	) {
		return nil
	}
	validator, err := s.buildValidator(
		ctx,
		uow,
		request.Validator.Type,
		&request.Validator.FileID,
		request.Validator.UserContext,
	)
	if err != nil {
		return err
	}
	t.Validator = validator
	*changes = true
	return nil
}

func (s *BlockTemplateService) buildValidator(
	ctx context.Context,
	uow BlockTemplateUoW,
	vType string,
	fileID *int64,
	validatorContext map[string]any,
) (*domblock.Validator, error) {
	if vType == "" {
		return nil, meta.NewEntityValErrorField(
			"BlockTemplate",
			"validator.type",
			"is required",
		)
	}
	if fileID == nil {
		return nil, meta.NewEntityValErrorField(
			"BlockTemplate",
			"validator.file",
			"is required",
		)
	}
	if *fileID <= 0 {
		return nil, meta.NewEntityValErrorField(
			"BlockTemplate",
			"validator.file",
			"must be greater than 0",
		)
	}

	file, err := s.dataFileByID(ctx, uow, *fileID)
	if err != nil {
		return nil, err
	}
	validator, err := domblock.NewValidator(
		domblock.ValidatorType(vType),
		file,
		domblock.ValidationContext{UserContext: validatorContext},
	)
	if err != nil {
		return nil, meta.NewEntityValErrorField("BlockTemplate", "validator.type", err.Error())
	}
	return validator, nil
}

func (s *BlockTemplateService) dataSourceByID(
	ctx context.Context,
	uow BlockTemplateUoW,
	id int64,
) (datasource.GenericDataSource, error) {
	repoProvider, ok := uow.(dataSourceRepoProvider)
	if !ok {
		return datasource.GenericDataSource{ID: id}, nil
	}
	repo := repoProvider.DataSourceRepo()
	if repo == nil {
		return datasource.GenericDataSource{ID: id}, nil
	}
	item, err := repo.GetByID(ctx, id)
	if err != nil {
		return datasource.GenericDataSource{}, err
	}
	return item.Obj, nil
}

func (s *BlockTemplateService) dataFileByID(
	ctx context.Context,
	uow BlockTemplateUoW,
	id int64,
) (datasource.DataFile, error) {
	file := datasource.DataFile{ID: id}
	repoProvider, ok := uow.(dataFileRepoProvider)
	if !ok {
		return file, nil
	}
	repo := repoProvider.DataFileRepo()
	if repo == nil {
		return file, nil
	}
	item, err := repo.GetByID(ctx, id)
	if err != nil {
		return datasource.DataFile{}, err
	}
	file = item.Obj
	if err := repo.FillContents(ctx, &file); err != nil {
		return datasource.DataFile{}, err
	}
	return file, nil
}

type dataSourceRepoProvider interface {
	DataSourceRepo() repository.DataSourceRepository
}

type dataFileRepoProvider interface {
	DataFileRepo() repository.DataFileRepository
}

func validatorMatches(
	validator *domblock.Validator,
	vType string,
	fileID *int64,
	validatorContext map[string]any,
) bool {
	if validator == nil {
		return vType == "" && fileID == nil && validatorContext == nil
	}
	return fileID != nil &&
		string(validator.Type) == vType &&
		validator.File.ID == *fileID &&
		reflect.DeepEqual(validator.Context.UserContext, validatorContext)
}

func mapBlockTemplates(items []meta.WithMeta[domblock.BlockTemplate]) []BlockTemplate {
	res := make([]BlockTemplate, 0, len(items))
	for _, item := range items {
		res = append(res, mapBlockTemplate(item))
	}
	return res
}

func mapBlockTemplate(item meta.WithMeta[domblock.BlockTemplate]) BlockTemplate {
	return BlockTemplate{
		ID:         item.Obj.ID,
		Name:       item.Obj.Name,
		Infra:      item.GetLink("Infra"),
		FormFields: item.Obj.FormFields,
		Validator:  mapValidator(item.Obj.Validator, item.GetLink("ValidatorFile")),
		IaC: IaC{
			DataSource: mapDataSourceLink(item.Obj.Module.Source, item.GetLink("DataSource")),
			Path:       item.Obj.Module.Path,
		},
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
}

func mapValidator(validator *domblock.Validator, fileLink meta.Link) Validator {
	if validator == nil {
		return Validator{}
	}
	if fileLink.IsEmpty() && validator.File.ID > 0 {
		fileLink = meta.Link{ID: validator.File.ID, Name: validator.File.Path}
	}
	return Validator{
		Type:    string(validator.Type),
		File:    fileLink,
		Context: validator.Context.UserContext,
	}
}

func mapDataSourceLink(source datasource.GenericDataSource, link meta.Link) meta.Link {
	if !link.IsEmpty() {
		return link
	}
	if source.ID == 0 {
		return meta.EmptyLink
	}
	return meta.Link{ID: source.ID, Name: source.Name}
}
