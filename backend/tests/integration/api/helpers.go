//go:build integration

package api

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/stretchr/testify/suite"
)

type listResponse[T any] struct {
	Total    int  `json:"total"`
	LastPage bool `json:"last_page"`
	Items    []T  `json:"items"`
}

// jsonLink matches API relation objects {"id":N,"name":"..."}.
type jsonLink struct {
	ID   int64  `json:"id"`
	Name string `json:"name,omitempty"`
}

type errorResponse struct {
	Category string `json:"category"`
	Extra    struct {
		FieldErrors []struct {
			FieldName string `json:"field_name"`
		} `json:"field_errors"`
	} `json:"extra"`
}

type httpHelpers struct {
	require *suite.Suite
	baseURL string
}

func newHTTPHelpers(s *suite.Suite, baseURL string) httpHelpers {
	return httpHelpers{
		require: s,
		baseURL: baseURL,
	}
}

func (h *httpHelpers) postJSON(path string, body any) *http.Response {
	payload, err := json.Marshal(body)
	h.require.Require().NoError(err)
	resp, err := http.Post(h.baseURL+path, "application/json", bytes.NewReader(payload))
	h.require.Require().NoError(err)
	return resp
}

func (h *httpHelpers) patchJSON(path string, body any) *http.Response {
	payload, err := json.Marshal(body)
	h.require.Require().NoError(err)
	req, err := http.NewRequest(http.MethodPatch, h.baseURL+path, bytes.NewReader(payload))
	h.require.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	h.require.Require().NoError(err)
	return resp
}

func (h *httpHelpers) delete(path string) *http.Response {
	req, err := http.NewRequest(http.MethodDelete, h.baseURL+path, nil)
	h.require.Require().NoError(err)
	resp, err := http.DefaultClient.Do(req)
	h.require.Require().NoError(err)
	return resp
}

func (h *httpHelpers) deleteJSON(path string, body any) *http.Response {
	payload, err := json.Marshal(body)
	h.require.Require().NoError(err)
	req, err := http.NewRequest(http.MethodDelete, h.baseURL+path, bytes.NewReader(payload))
	h.require.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	h.require.Require().NoError(err)
	return resp
}

func (h *httpHelpers) get(path string) *http.Response {
	resp, err := http.Get(h.baseURL + path)
	h.require.Require().NoError(err)
	return resp
}
