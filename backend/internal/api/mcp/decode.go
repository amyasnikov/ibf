package mcp

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin/binding"

	"github.com/amyasnikov/infrabuf/internal/api/rest"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type querySet interface {
	repository.QueryOptionSet
	SetCaller(user.User)
	UpdateRaw(map[string][]string)
}

// decodeBody mirrors gin's ShouldBindJSON: a missing body is io.EOF, then JSON decoding and binding validation.
func decodeBody[T any](body map[string]any) (T, error) {
	var request T
	if body == nil {
		return request, io.EOF
	}
	data, err := json.Marshal(body)
	if err != nil {
		return request, err
	}
	if err := json.Unmarshal(data, &request); err != nil {
		return request, err
	}
	return request, binding.Validator.ValidateStruct(request)
}

func decodeQuery[Q querySet](query map[string]any, caller user.User, qset Q) Q {
	qset.SetCaller(caller)
	values := make(url.Values, len(query))
	for key, value := range query {
		if items, ok := value.([]any); ok {
			for _, item := range items {
				values.Add(key, queryValue(item))
			}
			continue
		}
		values.Add(key, queryValue(value))
	}
	qset.UpdateRaw(values)
	return qset
}

// queryValue formats a JSON scalar as a URL query value; JSON numbers must not use exponent notation.
func queryValue(value any) string {
	if number, ok := value.(float64); ok {
		return strconv.FormatFloat(number, 'f', -1, 64)
	}
	return fmt.Sprint(value)
}

func operationID(input ExecuteInput) (int64, error) {
	if input.ID == nil {
		return 0, meta.NewEntityValErrorField("Request", "id", "required")
	}
	if *input.ID <= 0 {
		return 0, requestError{kind: rest.ErrorKindMalformed, detail: "invalid id"}
	}
	return *input.ID, nil
}
