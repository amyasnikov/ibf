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

type Job struct {
	ID        int64           `json:"id"`
	Workflow  string          `json:"workflow"`
	Arguments json.RawMessage `json:"arguments,omitempty" swaggertype:"object"`
}

type BriefEntry struct {
	ID        int64           `json:"id"`
	CreatedAt time.Time       `json:"created_at"`
	Actor     meta.Link       `json:"actor"`
	Object    meta.EntityLink `json:"object"`
	Context   meta.EntityLink `json:"context"`
	Action    AuditAction     `json:"action"`
	Job       *Job            `json:"job,omitempty"`
}

// Change holds Go values in Old and Value; callers must not pre-encode them as JSON.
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
	Changes       []Change `json:"changes"`
	SecretChanges []string `json:"secret_changes"`
}

type DetailsStatus string

const (
	DetailsStatusAvailable DetailsStatus = "available"
	DetailsStatusForbidden DetailsStatus = "forbidden"
)

type Entry struct {
	BriefEntry
	DetailsStatus DetailsStatus `json:"details_status,omitempty"`
	Diff          *Diff         `json:"diff,omitempty"`
	OwnerTeams    []int64       `json:"-"`
}
