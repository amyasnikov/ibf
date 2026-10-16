package audit

import domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"

type Entry struct {
	domainaudit.BriefEntry
	Diff domainaudit.Diff `json:"diff"`
}
