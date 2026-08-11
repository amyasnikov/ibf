package jobs

import (
	"time"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type LogMessage struct {
	Timestamp time.Time      `json:"timestamp"`
	Message   string         `json:"message"`
	Level     string         `json:"level"`
	Extra     map[string]any `json:"extra,omitempty"`
}

type JobListItem struct {
	ID         int64          `json:"id"`
	Workflow   string         `json:"workflow"`
	Status     string         `json:"status"`
	Arguments  map[string]any `json:"arguments"`
	StartedAt  *time.Time     `json:"started_at"`
	FinishedAt *time.Time     `json:"finished_at"`
	StartedBy  meta.Link      `json:"started_by"`
}

type Job struct {
	JobListItem
	Output map[string]any `json:"output"`
	Logs   []LogMessage   `json:"logs"`
}
