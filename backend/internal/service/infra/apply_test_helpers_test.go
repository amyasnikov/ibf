package infra

import (
	"context"
	"time"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

const applyTestJobID int64 = 99

func applyWorkerCtx() context.Context {
	return domainjob.ContextWithJobID(context.Background(), applyTestJobID)
}

func lockedTenantMeta(tenant domaininfra.InfraTenant) meta.WithMeta[domaininfra.InfraTenant] {
	m := meta.NewMeta(tenant, time.Now().UTC(), time.Now().UTC())
	m.SetLink("LockedBy", meta.Link{ID: applyTestJobID, Name: "workflow"})
	return m
}
