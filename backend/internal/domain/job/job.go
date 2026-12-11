package job

import (
	"encoding/json"
	"time"

	"github.com/amyasnikov/ibf/internal/domain/meta"
)

type JobStatus string

const (
	JobStatusPending            JobStatus = "pending"
	JobStatusRunning            JobStatus = "running"
	JobStatusCompleted          JobStatus = "completed"
	JobStatusPartiallyCompleted JobStatus = "partially_completed"
	JobStatusFailed             JobStatus = "failed"
	JobStatusCancelled          JobStatus = "cancelled"
)

type Workflow string

const (
	WorkflowDSSync                 Workflow = "datasource_sync"
	WorkflowProviderTypeSchemaSync Workflow = "provider_type_schema_sync"
	WorkflowProviderSync           Workflow = "provider_sync"
	WorkflowCalcDiff               Workflow = "calc_diff"
	WorkflowApplyPlanned           Workflow = "apply_planned"
	WorkflowCalcImport             Workflow = "calc_import"
	WorkflowDoImport               Workflow = "do_import"
)

type LogLevel string

func (w Workflow) HoldsInfraWorkLock() bool {
	switch w {
	case WorkflowProviderSync, WorkflowCalcDiff, WorkflowApplyPlanned, WorkflowCalcImport, WorkflowDoImport:
		return true
	default:
		return false
	}
}

const (
	LogLevelInfo    LogLevel = "info"
	LogLevelWarning LogLevel = "warning"
	LogLevelError   LogLevel = "error"
)

type LogMessage struct {
	Timestamp time.Time      `json:"timestamp"`
	Message   string         `json:"message"`
	Level     LogLevel       `json:"level"`
	Extra     map[string]any `json:"extra,omitempty"`
}

type Job struct {
	ID         int64
	RiverJobID int64
	Workflow   Workflow
	Arguments  []byte
	Output     []byte
	Logs       []LogMessage
	Status     JobStatus
	StartedBy  meta.Link
	OwnerTeams []int64
	StartedAt  *time.Time
	FinishedAt *time.Time
}

func (j *Job) UnmarshalArgs(args any) error {
	if err := json.Unmarshal(j.Arguments, args); err != nil {
		return err
	}
	return nil
}

func (j *Job) Start() {
	j.Status = JobStatusRunning
	now := time.Now().UTC()
	j.StartedAt = &now
}

func (j *Job) Complete() {
	j.Status = JobStatusCompleted
	now := time.Now().UTC()
	j.FinishedAt = &now
}

func (j *Job) CompletePartially() {
	j.Status = JobStatusPartiallyCompleted
	now := time.Now().UTC()
	j.FinishedAt = &now
}

func (j *Job) Fail(errStr string) {
	j.Status = JobStatusFailed
	now := time.Now().UTC()
	j.FinishedAt = &now
	j.Logs = append(j.Logs, LogMessage{
		Timestamp: now,
		Message:   errStr,
		Level:     LogLevelError,
	})
}

func (j *Job) Cancel() {
	j.Status = JobStatusCancelled
	now := time.Now().UTC()
	j.FinishedAt = &now
}

func (j Job) AsLink() meta.Link {
	return meta.Link{
		ID:   j.ID,
		Name: string(j.Workflow),
	}
}

func (j Job) Terminated() bool {
	return j.Status == JobStatusCompleted || j.Status == JobStatusPartiallyCompleted ||
		j.Status == JobStatusFailed || j.Status == JobStatusCancelled
}
