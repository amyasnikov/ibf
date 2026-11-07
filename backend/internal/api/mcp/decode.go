package mcp

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"

	"github.com/gin-gonic/gin/binding"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type querySet interface {
	repository.QueryOptionSet
	SetCaller(user.User)
	UpdateRaw(map[string][]string)
}

func decodeBody[T any](body map[string]any, optional bool) (T, error) {
	var request T
	if body == nil {
		if optional {
			return request, nil
		}
		return request, io.EOF
	}
	data, err := json.Marshal(body)
	if err != nil {
		return request, err
	}
	if err := json.Unmarshal(data, &request); err != nil {
		return request, err
	}
	if err := binding.Validator.ValidateStruct(request); err != nil {
		return request, err
	}
	return request, nil
}

func decodeQuery[Q querySet](query map[string]any, caller user.User, qset Q) (Q, error) {
	qset.SetCaller(caller)
	values := make(url.Values, len(query))
	for key, value := range query {
		switch value := value.(type) {
		case []any:
			for _, item := range value {
				values.Add(key, fmt.Sprint(item))
			}
		case []string:
			values[key] = append(values[key], value...)
		default:
			values.Add(key, fmt.Sprint(value))
		}
	}
	qset.UpdateRaw(values)
	return qset, nil
}

func operationID(input ExecuteInput, required bool) (int64, error) {
	if input.ID == nil {
		if required {
			return 0, meta.NewEntityValErrorField("Request", "id", "required")
		}
		return 0, nil
	}
	if *input.ID <= 0 {
		return 0, malformedError("invalid id")
	}
	return *input.ID, nil
}
