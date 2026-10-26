//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	domblock "github.com/amyasnikov/infrabuf/internal/domain/block"
)

func (s *BlockAPISuite) TestOwnerManagedDependencies() {
	ctx := context.Background()
	rootTemplate := s.createBlockTemplate(ctx, "root", []domblock.Field{})
	childTemplate := s.createBlockTemplate(ctx, "child", []domblock.Field{
		domblock.BlockField{
			BaseField:       domblock.BaseField{Name: "parent", Mode: domblock.FieldModeOptional},
			BlockTemplateID: rootTemplate.ID, BlockAccessor: "outputs.id",
		},
	})
	create := func(name string, templateID int64, managed bool, values map[string]any, status int) int64 {
		resp := s.http.postJSON("/api/v1/blocks", map[string]any{
			"scope": s.scopeID, "name": name, "block_template": templateID, "owner_managed": managed, "values": values,
		})
		defer resp.Body.Close()
		s.Require().Equal(status, resp.StatusCode)
		if status != http.StatusCreated {
			var apiErr errorResponse
			s.Require().NoError(json.NewDecoder(resp.Body).Decode(&apiErr))
			s.Require().NotEmpty(apiErr.Extra.FieldErrors)
			s.Equal("values", apiErr.Extra.FieldErrors[0].FieldName)
			return 0
		}
		var created blockCreateResponse
		s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
		s.Equal(managed, s.fetchBlock(created.ID).OwnerManaged)
		return created.ID
	}
	managedRoot := create("managed", rootTemplate.ID, true, map[string]any{}, http.StatusCreated)
	ordinaryRoot := create("ordinary", rootTemplate.ID, false, map[string]any{}, http.StatusCreated)
	managedChild := create("managed_child", childTemplate.ID, true,
		map[string]any{"parent": managedRoot}, http.StatusCreated)
	create("bad_child", childTemplate.ID, true, map[string]any{"parent": ordinaryRoot}, http.StatusUnprocessableEntity)
	ordinaryChild := create("ordinary_child", childTemplate.ID, false,
		map[string]any{"parent": ordinaryRoot}, http.StatusCreated)
	create("ordinary_on_managed", childTemplate.ID, false, map[string]any{"parent": managedRoot}, http.StatusCreated)
	create("optional", childTemplate.ID, true, map[string]any{}, http.StatusCreated)

	path := fmt.Sprintf("/api/v1/blocks/%d", managedChild)
	resp := s.http.patchJSON(path, map[string]any{"values": map[string]any{"parent": ordinaryRoot}})
	resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	s.JSONEq(fmt.Sprintf(`{"parent":%d}`, managedRoot), string(s.fetchBlock(managedChild).Values))
	for _, parent := range []any{nil, managedRoot} {
		resp = s.http.patchJSON(path, map[string]any{"values": map[string]any{"parent": parent}})
		resp.Body.Close()
		s.Equal(http.StatusOK, resp.StatusCode)
	}

	resp = s.http.get(fmt.Sprintf("/api/v1/infras/%d/blocks?scope=%d", s.infraID, s.scopeID))
	var page listResponse[blockResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&page))
	resp.Body.Close()
	for _, id := range []int64{managedRoot, managedChild} {
		found := false
		for i := range page.Items {
			if page.Items[i].ID == id {
				found = true
				s.True(page.Items[i].OwnerManaged)
			}
		}
		s.True(found)
	}
	resp = s.http.delete(fmt.Sprintf("/api/v1/blocks/%d", ordinaryRoot))
	resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)
	resp = s.http.get(fmt.Sprintf("/api/v1/blocks/%d", ordinaryChild))
	resp.Body.Close()
	s.Equal(http.StatusNotFound, resp.StatusCode)
	s.True(s.fetchBlock(managedChild).OwnerManaged)
	resp = s.http.delete(fmt.Sprintf("/api/v1/blocks/%d", managedRoot))
	resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)
	resp = s.http.get(path)
	resp.Body.Close()
	s.Equal(http.StatusNotFound, resp.StatusCode)
}
