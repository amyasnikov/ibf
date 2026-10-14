package audit

import (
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

type EntityLink struct {
	EntityType meta.EntityType `json:"entity_type"`
	ID         int64           `json:"id"`
	Name       string          `json:"name"`
}

func (l EntityLink) MarshalJSON() ([]byte, error) {
	if l.ID == 0 {
		return []byte("null"), nil
	}
	type alias EntityLink
	return json.Marshal(alias(l))
}

type Brief struct {
	ID        int64      `json:"id"`
	CreatedAt time.Time  `json:"created_at"`
	Actor     meta.Link  `json:"actor"`
	Object    EntityLink `json:"object"`
	Context   EntityLink `json:"context"`
	Action    Action     `json:"action"`
	Operation string     `json:"operation,omitempty"`
	Job       meta.Link  `json:"job"`
}

type Diff struct {
	Before          json.RawMessage `json:"before" swaggertype:"object"`
	After           json.RawMessage `json:"after" swaggertype:"object"`
	RedactedChanges []string        `json:"redacted_changes"`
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
