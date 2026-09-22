//go:build integration

package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/tests/integration/helpers"
)

type CustomFilterAPISuite struct {
	helpers.APISuite
	http    httpHelpers
	scopeID int64
}

type customFilterResponse struct {
	ID             int64           `json:"id"`
	Type           string          `json:"type"`
	BoundTo        int64           `json:"bound_to"`
	Name           string          `json:"name"`
	BelongsToOwner bool            `json:"belongs_to_owner"`
	Weight         uint16          `json:"weight"`
	Filters        json.RawMessage `json:"filters"`
}

func (s *CustomFilterAPISuite) SetupTest() {
	s.TruncateTables("custom_filters", "infra_scopes", "infras", "teams")
	var teamID, infraID int64
	s.Require().NoError(s.Pool.QueryRow(s.Ctx,
		`INSERT INTO teams (short_name, full_name) VALUES ('OWN', 'Owner') RETURNING id`,
	).Scan(&teamID))
	s.Require().NoError(s.Pool.QueryRow(s.Ctx,
		`INSERT INTO infras (team_id, name, executable, type, dedup_length)
		 VALUES ($1, 'core', 'tofu', 'terraform', 3) RETURNING id`, teamID,
	).Scan(&infraID))
	s.Require().NoError(s.Pool.QueryRow(s.Ctx,
		`INSERT INTO infra_scopes (infra_id, name, deduplicator)
		 VALUES ($1, 'prod', 'prd') RETURNING id`, infraID,
	).Scan(&s.scopeID))
	s.http = newHTTPHelpers(&s.Suite, s.BaseURL)
}

func (s *CustomFilterAPISuite) TestCRUDOrderingPaginationAndDeletePreview() {
	zetaID := s.createFilter("zeta", true, 5)
	alphaID := s.createFilter("alpha", true, 5)
	s.createFilter("consumer", false, 1000)

	resp := s.http.get(fmt.Sprintf("/api/v1/scopes/%d/customfilters?page=1&size=2", s.scopeID))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)
	var page listResponse[customFilterResponse]
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&page))
	s.Equal(3, page.Total)
	s.False(page.LastPage)
	s.Require().Len(page.Items, 2)
	s.Equal([]string{"alpha", "zeta"}, []string{page.Items[0].Name, page.Items[1].Name})

	got := s.fetchFilter(alphaID)
	s.Equal("block", got.Type)
	s.Equal(s.scopeID, got.BoundTo)
	s.JSONEq(`{"status":"new"}`, string(got.Filters))

	resp = s.http.patchJSON(fmt.Sprintf("/api/v1/customfilters/%d", alphaID), map[string]any{
		"name": "changed", "belongs_to_owner": false, "weight": 1001,
		"filters": map[string]any{"status": "changed"},
	})
	resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)
	got = s.fetchFilter(alphaID)
	s.Equal("changed", got.Name)
	s.False(got.BelongsToOwner)
	s.Equal(uint16(1001), got.Weight)
	s.JSONEq(`{"status":"changed"}`, string(got.Filters))

	resp = s.http.get(fmt.Sprintf("/api/v1/customfilters/%d/delete-preview", alphaID))
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)
	var preview meta.DeletePreview
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&preview))
	s.True(preview.CanDelete)
	s.Equal(meta.EntityTypeCustomFilter, preview.Target.Entity)
	s.Zero(preview.PreventingDeletion.Total)
	s.Zero(preview.CascadeDeleted.Total)

	resp = s.http.delete(fmt.Sprintf("/api/v1/customfilters/%d", zetaID))
	resp.Body.Close()
	s.Equal(http.StatusNoContent, resp.StatusCode)
	resp = s.http.get(fmt.Sprintf("/api/v1/customfilters/%d", zetaID))
	resp.Body.Close()
	s.Equal(http.StatusNotFound, resp.StatusCode)
}

func (s *CustomFilterAPISuite) TestCreateValidationAndDuplicateName() {
	resp := s.http.postJSON("/api/v1/customfilters", map[string]any{
		"type": "block", "name": "unbound", "belongs_to_owner": true, "weight": 0,
		"filters": map[string]any{"status": "new"},
	})
	resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)

	resp = s.http.postJSON("/api/v1/customfilters", map[string]any{
		"type": "block", "bound_to": s.scopeID,
		"name": "bad", "belongs_to_owner": true, "weight": 0, "filters": []any{},
	})
	defer resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)

	s.createFilter("same", true, 0)
	resp = s.http.postJSON("/api/v1/customfilters", map[string]any{
		"type": "block", "bound_to": s.scopeID,
		"name": "same", "belongs_to_owner": true, "weight": 1,
		"filters": map[string]any{"status": "changed"},
	})
	defer resp.Body.Close()
	s.Equal(http.StatusUnprocessableEntity, resp.StatusCode)
	var apiErr errorResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&apiErr))
	s.Equal("validation", apiErr.Category)
	s.Require().NotEmpty(apiErr.Extra.FieldErrors)
	s.Equal("name", apiErr.Extra.FieldErrors[len(apiErr.Extra.FieldErrors)-1].FieldName)
}

func (s *CustomFilterAPISuite) createFilter(name string, owner bool, weight uint16) int64 {
	resp := s.http.postJSON("/api/v1/customfilters", map[string]any{
		"type": "block", "bound_to": s.scopeID,
		"name": name, "belongs_to_owner": owner, "weight": weight,
		"filters": map[string]any{"status": "new"},
	})
	defer resp.Body.Close()
	s.Require().Equal(http.StatusCreated, resp.StatusCode)
	var created struct {
		ID int64 `json:"id"`
	}
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&created))
	return created.ID
}

func (s *CustomFilterAPISuite) fetchFilter(id int64) customFilterResponse {
	resp := s.http.get(fmt.Sprintf("/api/v1/customfilters/%d", id))
	defer resp.Body.Close()
	s.Require().Equal(http.StatusOK, resp.StatusCode)
	var filter customFilterResponse
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&filter))
	return filter
}

func TestCustomFilterAPISuite(t *testing.T) {
	suite.Run(t, new(CustomFilterAPISuite))
}
