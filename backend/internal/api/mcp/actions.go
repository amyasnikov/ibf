package mcp

import (
	"context"
	"fmt"

	"github.com/amyasnikov/infrabuf/internal/api/rest"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/service/auth"
	"github.com/amyasnikov/infrabuf/internal/service/infra"
	"github.com/amyasnikov/infrabuf/internal/service/jobs"
	"github.com/amyasnikov/infrabuf/internal/service/settings"
)

func updateSettings(s *settings.SettingsService) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		request, err := decodeBody[settings.SettingsUpdateRequest](input.Body, false)
		if err != nil {
			return nil, err
		}
		if err := s.Update(ctx, caller, request); err != nil {
			return nil, err
		}
		return rest.MessageResponse{Message: "settings updated"}, nil
	}
}

func addMembers(s *auth.TeamService) operationExecutor {
	return changeMembers("members added", s.AddMembers)
}

func removeMembers(s *auth.TeamService) operationExecutor {
	return changeMembers("", s.RemoveMembers)
}

func changeMembers(
	message string,
	fn func(context.Context, user.User, int64, auth.TeamMembersRequest) error,
) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		id, err := operationID(input, true)
		if err != nil {
			return nil, err
		}
		request, err := decodeBody[auth.TeamMembersRequest](input.Body, false)
		if err != nil {
			return nil, err
		}
		if err := fn(ctx, caller, id, request); err != nil {
			return nil, err
		}
		if message == "" {
			return map[string]any{"result": nil}, nil
		}
		return rest.MessageResponse{Message: message}, nil
	}
}

func calcDiff(s *infra.InfraScopeService) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		id, err := operationID(input, true)
		if err != nil {
			return nil, err
		}
		request, err := decodeBody[infra.InfraScopeApplyRequest](input.Body, true)
		if err != nil {
			return nil, err
		}
		return s.ScheduleCalcDiff(ctx, caller, id, request.BlockIDs)
	}
}

func applyPlanned(s *infra.InfraScopeService) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		id, err := operationID(input, true)
		if err != nil {
			return nil, err
		}
		request, err := decodeBody[infra.InfraScopeApplyPlannedRequest](input.Body, false)
		if err != nil {
			return nil, err
		}
		return s.ScheduleApplyPlanned(ctx, caller, id, request.PlanJobID)
	}
}

func calcImport(s *infra.InfraScopeService) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		id, err := operationID(input, true)
		if err != nil {
			return nil, err
		}
		request, err := decodeBody[infra.InfraScopeCalcImportRequest](input.Body, false)
		if err != nil {
			return nil, err
		}
		return s.ScheduleCalcImport(ctx, caller, id, request.BlockIDs)
	}
}

func doImport(s *infra.InfraScopeService) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		id, err := operationID(input, true)
		if err != nil {
			return nil, err
		}
		request, err := decodeBody[infra.InfraScopeDoImportRequest](input.Body, false)
		if err != nil {
			return nil, err
		}
		return s.ScheduleDoImport(ctx, caller, id, request.ImportResources)
	}
}

func cancelJob(s *jobs.JobService) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		id, err := operationID(input, true)
		if err != nil {
			return nil, err
		}
		if err := s.Cancel(ctx, caller, id); err != nil {
			return nil, err
		}
		return rest.MessageResponse{Message: fmt.Sprintf("job %d cancelled", id)}, nil
	}
}
