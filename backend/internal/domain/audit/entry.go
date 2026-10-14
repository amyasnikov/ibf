package audit

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

type Action string

const (
	ActionCreate  Action = "create"
	ActionUpdate  Action = "update"
	ActionDelete  Action = "delete"
	ActionExecute Action = "execute"
)

type Brief struct {
	ID        int64           `json:"id"`
	CreatedAt time.Time       `json:"created_at"`
	Actor     meta.Link       `json:"actor"`
	Object    meta.EntityLink `json:"object"`
	Context   meta.EntityLink `json:"context"`
	Action    Action          `json:"action"`
	Workflow  string          `json:"workflow,omitempty"`
	Job       meta.Link       `json:"job"`
}

type Change struct {
	Op   string `json:"op" enums:"add,remove,replace"`
	Path string `json:"path"`
	// Old is any JSON value, including null; present for remove and replace.
	Old any `json:"old,omitempty"`
	// Value is any JSON value, including null; present for add and replace.
	Value any `json:"value,omitempty"`
}

func (c Change) MarshalJSON() ([]byte, error) {
	// Presence follows the operation so null and zero values survive serialization.
	fields := map[string]any{"op": c.Op, "path": c.Path}
	if c.Op != "add" {
		fields["old"] = c.Old
	}
	if c.Op != "remove" {
		fields["value"] = c.Value
	}
	return json.Marshal(fields)
}

func (c *Change) UnmarshalJSON(data []byte) error {
	type change Change
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	return decoder.Decode((*change)(c))
}

type Diff struct {
	Changes       []Change        `json:"changes"`
	SecretChanges []string        `json:"secret_changes"`
	Parameters    json.RawMessage `json:"parameters,omitempty" swaggertype:"object"`
}

type ReadAccess struct {
	TeamIDs []int64 `json:"team_ids"`
}

type Entry struct {
	Brief
	Diff       Diff       `json:"diff"`
	ScopeID    int64      `json:"-"`
	ReadAccess ReadAccess `json:"-"`
}
