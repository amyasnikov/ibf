package audit

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

type AuditAction string

const (
	ActionCreate  AuditAction = "create"
	ActionUpdate  AuditAction = "update"
	ActionDelete  AuditAction = "delete"
	ActionExecute AuditAction = "execute"
)

type BriefEntry struct {
	ID        int64           `json:"id"`
	CreatedAt time.Time       `json:"created_at"`
	Actor     meta.Link       `json:"actor"`
	Object    meta.EntityLink `json:"object"`
	Context   meta.EntityLink `json:"context"`
	Action    AuditAction     `json:"action"`
	Workflow  string          `json:"workflow,omitempty"`
	Job       meta.Link       `json:"job"`
}

type Change struct {
	Op    string `json:"op" enums:"add,remove,replace"`
	Path  string `json:"path"`
	Old   any    `json:"old"`   // null for add
	Value any    `json:"value"` // null for remove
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
	BriefEntry
	Diff       Diff       `json:"diff"`
	ScopeID    int64      `json:"-"`
	ReadAccess ReadAccess `json:"-"`
}
