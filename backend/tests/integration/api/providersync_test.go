//go:build integration

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/suite"

	"github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/entrypoints"
	"github.com/amyasnikov/ibf/internal/infra/db"
	"github.com/amyasnikov/ibf/internal/infra/worker"
	"github.com/amyasnikov/ibf/internal/service/provider"
	"github.com/amyasnikov/ibf/tests/integration/helpers"
)

const syncConfigPath = "/api/infras/1/providersync"

const (
	deviceRule = `{"provider_type":1,"enabled":true,"file":"network.json","name_path":"/name",
		"fields":[{"field_name":"host","path":"/address"}]}`
	otherRule = `{"provider_type":2,"enabled":true,"file":"other.json","name_path":"/name"}`
	syncSetup = `{"data_source":1,"rules":[` + deviceRule + `,` + otherRule + `]}`
)

type ProviderSyncAPISuite struct {
	helpers.APISuite
}

func TestProviderSyncAPISuite(t *testing.T) {
	suite.Run(t, new(ProviderSyncAPISuite))
}

func (s *ProviderSyncAPISuite) SetupTest() {
	s.TruncateTables("teams", "jobs", "river_job")
	s.exec(`
		INSERT INTO teams (id, short_name, full_name) VALUES (1, 'NET', 'Network'), (2, 'OTHER', 'Other');
		INSERT INTO infras (id, team_id, name) VALUES (1, 1, 'devices');
		INSERT INTO data_sources (id, team_id, name, type)
		VALUES (1, 1, 'inventory', 'local'), (2, 2, 'foreign-inventory', 'local');
		INSERT INTO provider_types (id, infra_id, name, link, version, schema, default_values)
		VALUES (1, 1, 'device', 'example/device', '1',
		        '{"provider":{"type":"object","properties":{"host":{"type":"string"},"port":{"type":"number"},"location":{"type":"string"}},"required":["host","port"]}}',
		        '{"port":443}'),
		       (2, 1, 'other', 'example/other', '1', '{"provider":{"type":"object"}}', '{}'),
		       (3, 1, 'unsynced', 'example/unsynced', '1', '{}', '{}');
		INSERT INTO data_files (data_source_id, path, data, checksum)
		VALUES (1, 'network.json', '[]', md5('[]')), (1, 'other.json', '[]', md5('[]'));
		INSERT INTO infra_scopes (id, infra_id, name, deduplicator)
		VALUES (91, 1, 'site-a', 'a'), (92, 1, 'site-b', 'b');`)
}

func (s *ProviderSyncAPISuite) TestConfigValidatesEnabledRulesAtomically() {
	unbound := `{"provider_type":1,"enabled":true,"file":"network.json","name_path":"/name"}`
	s.Contains(
		s.request(
			http.MethodPatch,
			syncConfigPath,
			`{"data_source":1,"rules":[`+unbound+`]}`,
			http.StatusUnprocessableEntity,
		),
		"requires a binding",
	)
	s.Contains(s.request(http.MethodGet, syncConfigPath, "", http.StatusOK), `"data_source":null`)
	s.request(http.MethodPatch, syncConfigPath, `{}`, http.StatusUnprocessableEntity)
	s.request(http.MethodPatch, syncConfigPath, `{"data_source":2}`, http.StatusUnprocessableEntity)
	s.Contains(
		s.request(http.MethodPatch, syncConfigPath, `{"rules":[`+deviceRule+`]}`, http.StatusUnprocessableEntity),
		"required while rules are configured",
	)
	s.request(http.MethodPatch, syncConfigPath, syncSetup, http.StatusOK)
	unknown := `{"provider_type":99,"file":"network.json","name_path":"/name"}`
	s.Contains(
		s.request(http.MethodPatch, syncConfigPath, `{"rules":[`+unknown+`]}`, http.StatusUnprocessableEntity),
		"must belong to this infra",
	)

	unsynced := `{"provider_type":3,"enabled":%t,"file":"network.json","name_path":"/name"}`
	rules := func(unsyncedEnabled bool) string {
		return `{"rules":[` + deviceRule + `,` + otherRule + `,` + fmt.Sprintf(unsynced, unsyncedEnabled) + `]}`
	}
	s.request(http.MethodPatch, syncConfigPath, rules(true), http.StatusUnprocessableEntity)
	s.request(http.MethodPatch, syncConfigPath, rules(false), http.StatusOK)

	// A rule that became invalid stays enabled until it is edited, and can always be disabled.
	s.exec(`UPDATE provider_types SET default_values = '{}' WHERE id = 1`)
	disabled := strings.Replace(deviceRule, `"enabled":true`, `"enabled":false`, 1)
	s.request(http.MethodPatch, syncConfigPath, `{"rules":[`+disabled+`,`+otherRule+`]}`, http.StatusOK)
	var config provider.SyncConfig
	s.Require().NoError(json.Unmarshal([]byte(s.request(http.MethodGet, syncConfigPath, "", http.StatusOK)), &config))
	s.Equal(int64(1), config.DataSource.ID)
	s.Require().Len(config.Rules, 2, "the rules list replaces all rules")
	s.False(config.Rules[0].Enabled)
	s.Equal("/name", config.Rules[0].NamePath)
	s.Equal("host", config.Rules[0].Fields[0].FieldName)
	s.True(config.Rules[1].Enabled)
	s.request(http.MethodPost, syncConfigPath, `{"provider_type_ids":[1]}`, http.StatusUnprocessableEntity)
	s.request(http.MethodPost, syncConfigPath, `{"provider_type_ids":[]}`, http.StatusUnprocessableEntity)

	s.Contains(s.request(http.MethodGet, "/api/datasources/1/delete-preview", "", http.StatusOK), `"can_delete":false`)
	s.request(http.MethodDelete, "/api/datasources/1", "", http.StatusConflict)
	s.request(http.MethodPatch, syncConfigPath, `{"rules":[],"data_source":null}`, http.StatusOK)
	s.Contains(s.request(http.MethodGet, "/api/datasources/1/delete-preview", "", http.StatusOK), `"can_delete":true`)
}

func (s *ProviderSyncAPISuite) TestSyncReconcilesEachTypeAndProtectsReferences() {
	portRule := `{"provider_type":1,"enabled":true,"file":"network.json","name_path":"/name",
		"fields":[{"field_name":"host","path":"/address"},{"field_name":"port","path":"/port"},
		{"field_name":"location","path":"/location"}]}`
	s.request(http.MethodPatch, syncConfigPath, `{"data_source":1,"rules":[`+portRule+`,`+otherRule+`]}`, http.StatusOK)
	s.exec(`
		INSERT INTO providers (id, infra_id, provider_type_id, name, values, managed_by_sync) VALUES
		  (91, 1, 1, 'retire-me', '{}', true), (92, 1, 1, 'keep', '{"host":"old"}', true),
		  (93, 1, 1, 'defaulted', '{}', true), (94, 1, 1, 'stateful', '{}', true),
		  (95, 1, 1, 'blocked', '{}', true), (96, 1, 1, 'manual', '{}', false),
		  (97, 1, 2, 'other', '{}', false), (98, 1, 2, 'keep-on-error', '{}', true);
		UPDATE infra_scopes SET default_provider_id = 93 WHERE id = 91;
		INSERT INTO infra_scope_providers (scope_id, provider_id) VALUES (92, 94);
		INSERT INTO block_templates (id, infra_id, name, validator_type, iac_data_source_id, iac_path)
		  VALUES (1, 1, 'network', 'none', 1, 'modules');
		INSERT INTO blocks (id, name, infra_id, scope_id, block_template_id) VALUES (1, 'block', 1, 92, 1);
		INSERT INTO dynamic_relations (type, src_block_id, dst_provider_id) VALUES ('block-provider', 1, 95); `)
	s.file(
		"network.json",
		`[{"name":"keep","address":"new","port":4.43e2},{"name":"renamed","address":"192.0.2.1","port":443},
		{"name":"manual"},{"name":"other"}]`,
	)
	s.file("other.json", "null")
	defer s.runWorker()()

	first := s.waitForSync(s.schedule(""))
	s.Require().Len(first.ProviderTypes, 2)
	r := first.ProviderTypes[0]
	s.Equal(1, r.Created)
	s.Equal(1, r.Updated)
	s.Equal(1, r.Deleted)
	s.ElementsMatch([]string{"manual", "other"}, r.Conflicts)
	s.Require().Len(r.Retained, 3)
	s.Contains(first.ProviderTypes[1].Error, "JSON array")
	s.Contains(s.request(http.MethodGet, "/api/providers/92", "", http.StatusOK), `"host":"new"`)
	s.request(http.MethodGet, "/api/providers/91", "", http.StatusNotFound)
	s.request(http.MethodGet, "/api/providers/98", "", http.StatusOK)
	s.request(http.MethodPatch, "/api/providers/93", `{"values":{"host":"manual"}}`, http.StatusUnprocessableEntity)

	repeat := s.waitForSync(s.schedule(`{"provider_type_ids":[1]}`))
	s.Require().Len(repeat.ProviderTypes, 1)
	s.Equal(2, repeat.ProviderTypes[0].Unchanged)
	s.Zero(repeat.ProviderTypes[0].Created)
	s.Zero(repeat.ProviderTypes[0].Updated)

	s.request(http.MethodPatch, "/api/providers/92", `{"managed_by_sync":false}`, http.StatusOK)
	s.request(http.MethodPatch, "/api/providers/96", `{"managed_by_sync":true}`, http.StatusOK)
	s.file("network.json", "[]")
	empty := s.waitForSync(s.schedule(`{"provider_type_ids":[1]}`))
	s.Equal(2, empty.ProviderTypes[0].Deleted)
	s.Contains(s.request(http.MethodGet, "/api/providers/92", "", http.StatusOK), `"managed_by_sync":false`)
	s.request(http.MethodGet, "/api/providers/96", "", http.StatusNotFound)

	// Removing a rule releases the providers of its type from sync.
	s.request(http.MethodPatch, syncConfigPath, `{"rules":[`+otherRule+`]}`, http.StatusOK)
	s.Contains(s.request(http.MethodGet, "/api/providers/93", "", http.StatusOK), `"managed_by_sync":false`)
	s.Contains(s.request(http.MethodGet, "/api/providers/98", "", http.StatusOK), `"managed_by_sync":true`)
}

func (s *ProviderSyncAPISuite) TestSyncReconcilesInventoryLargerThanABatch() {
	s.request(http.MethodPatch, syncConfigPath, `{"data_source":1,"rules":[`+deviceRule+`]}`, http.StatusOK)
	s.exec(`
		INSERT INTO providers (infra_id, provider_type_id, name, values, managed_by_sync)
		SELECT 1, 1, 'dev-' || i, jsonb_build_object('host', 'host-' || i), true
		FROM generate_series(1, 1200) AS i;
		UPDATE infra_scopes SET default_provider_id = (SELECT id FROM providers WHERE name = 'dev-1150')
		WHERE id = 91;`)
	records := make([]map[string]string, 0, 2300)
	for i := 1; i <= 1100; i++ {
		host := fmt.Sprintf("host-%d", i)
		if i <= 600 {
			host = "changed-" + host
		}
		records = append(records, map[string]string{"name": fmt.Sprintf("dev-%d", i), "address": host})
	}
	for i := 1; i <= 1200; i++ {
		records = append(records, map[string]string{"name": fmt.Sprintf("new-%d", i), "address": "192.0.2.1"})
	}
	inventory, err := json.Marshal(records)
	s.Require().NoError(err)
	s.file("network.json", string(inventory))
	defer s.runWorker()()

	result := s.waitForSync(s.schedule(`{"provider_type_ids":[1]}`))
	s.Require().Len(result.ProviderTypes, 1)
	r := result.ProviderTypes[0]
	s.Empty(r.Error)
	s.Equal(1200, r.Created)
	s.Equal(600, r.Updated)
	s.Equal(500, r.Unchanged)
	s.Equal(99, r.Deleted)
	s.Empty(r.Conflicts)
	s.Require().Len(r.Retained, 1)
	s.Equal("dev-1150", r.Retained[0].Provider.Name)
	var count int
	s.Require().NoError(s.Pool.QueryRow(s.Ctx, "SELECT count(*) FROM providers WHERE infra_id = 1").Scan(&count))
	s.Equal(2301, count)
}

func (s *ProviderSyncAPISuite) TestScopeAndInfraLocksExcludeEachOther() {
	s.request(http.MethodPatch, syncConfigPath, syncSetup, http.StatusOK)
	s.request(http.MethodPost, "/api/scopes/91/calcdiff", "", http.StatusOK)
	s.request(http.MethodPost, "/api/scopes/92/calcdiff", "", http.StatusOK)
	s.Contains(s.request(http.MethodPost, syncConfigPath, "", http.StatusConflict), "entity_locked")
	s.request(http.MethodPost, "/api/jobs/1/cancel", "", http.StatusOK)
	s.request(http.MethodPost, "/api/jobs/2/cancel", "", http.StatusOK)

	id := s.schedule("")
	s.NotZero(id)
	s.exec(`INSERT INTO infra_scopes (id, infra_id, name, deduplicator) VALUES (93, 1, 'site-c', 'c')`)
	s.Contains(s.request(http.MethodPost, "/api/scopes/93/calcdiff", "", http.StatusConflict), "entity_locked")
	s.request(http.MethodPatch, syncConfigPath, `{"rules":[]}`, http.StatusConflict)
	s.request(http.MethodPost, "/api/jobs/3/cancel", "", http.StatusOK)
	s.request(http.MethodPost, "/api/scopes/93/calcdiff", "", http.StatusOK)
}

func (s *ProviderSyncAPISuite) TestSyncSourceStaysInInfraTeam() {
	s.request(http.MethodPatch, syncConfigPath, `{"data_source":1}`, http.StatusOK)
	_, err := s.Pool.Exec(s.Ctx, `UPDATE infras SET team_id = 2 WHERE id = 1`)
	s.Require().ErrorContains(err, "infras_provider_sync_data_source_fkey")

	s.request(http.MethodDelete, "/api/teams/1", "", http.StatusNoContent)
	s.request(http.MethodGet, "/api/infras/1", "", http.StatusNotFound)
}

func (s *ProviderSyncAPISuite) TestConcurrentScopeAndSyncScheduling() {
	s.request(http.MethodPatch, syncConfigPath, syncSetup, http.StatusOK)
	start := make(chan struct{})
	type response struct {
		status int
		err    error
	}
	results := make(chan response, 2)
	for _, path := range []string{syncConfigPath, "/api/scopes/91/calcdiff"} {
		go func() {
			<-start
			resp, err := http.Post(s.BaseURL+path, "application/json", nil)
			if err != nil {
				results <- response{err: err}
				return
			}
			resp.Body.Close()
			results <- response{status: resp.StatusCode}
		}()
	}
	close(start)
	first, second := <-results, <-results
	s.Require().NoError(first.err)
	s.Require().NoError(second.err)
	s.ElementsMatch([]int{http.StatusOK, http.StatusConflict}, []int{first.status, second.status})
}

func (s *ProviderSyncAPISuite) TestRunningCancellationKeepsLockUntilWorkerReturns() {
	s.request(http.MethodPatch, syncConfigPath, syncSetup, http.StatusOK)
	w := &waitingProviderSyncWorker{
		started:   make(chan struct{}),
		cancelled: make(chan struct{}),
		finish:    make(chan struct{}, 1),
	}
	workers := river.NewWorkers()
	river.AddWorker(workers, w)
	withUoW := db.WithPgUoW(s.Pool, true, func(conn *pgxpool.Conn) worker.JobUoW { return db.NewPgUoW(conn) })
	client, err := river.NewClient(riverpgxv5.New(s.Pool), &river.Config{
		Queues:     map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 1}},
		Workers:    workers,
		Middleware: []rivertype.Middleware{worker.NewJobLogMiddleware(withUoW)},
	})
	s.Require().NoError(err)
	s.Require().NoError(client.Start(s.Ctx))
	defer func() {
		select {
		case w.finish <- struct{}{}:
		default:
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.NoError(client.StopAndCancel(ctx))
	}()
	s.Equal(int64(1), s.schedule(""))
	s.await(w.started)
	s.request(http.MethodPost, "/api/jobs/1/cancel", "", http.StatusOK)
	s.await(w.cancelled)
	s.request(http.MethodPost, "/api/scopes/91/calcdiff", "", http.StatusConflict)
	w.finish <- struct{}{}
	s.Eventually(func() bool {
		var status string
		var unlocked bool
		err := s.Pool.QueryRow(s.Ctx, `
			SELECT jobs.status, infras.locked_by_job_id IS NULL FROM jobs, infras
			WHERE jobs.id = 1 AND infras.id = 1`).Scan(&status, &unlocked)
		return err == nil && status == string(job.JobStatusCancelled) && unlocked
	}, 5*time.Second, 25*time.Millisecond)
}

type waitingProviderSyncWorker struct {
	river.WorkerDefaults[provider.SyncArgs]
	started   chan struct{}
	cancelled chan struct{}
	finish    chan struct{}
}

func (w *waitingProviderSyncWorker) Work(ctx context.Context, _ *river.Job[provider.SyncArgs]) error {
	close(w.started)
	<-ctx.Done()
	close(w.cancelled)
	<-w.finish
	return ctx.Err()
}

func (s *ProviderSyncAPISuite) await(signal <-chan struct{}) {
	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		s.Require().FailNow("timed out waiting for the worker")
	}
}

// runWorker runs a job worker until the returned function stops it.
func (s *ProviderSyncAPISuite) runWorker() (stop func()) {
	ctx, cancel := context.WithCancel(s.Ctx)
	stopped := make(chan error, 1)
	go func() {
		stopped <- (entrypoints.WorkerConfig{DBString: s.DBURL, MaxParallel: 2}).Run(ctx)
	}()
	return func() {
		cancel()
		s.NoError(<-stopped)
	}
}

func (s *ProviderSyncAPISuite) schedule(body string) int64 {
	var response jobResponse
	s.Require().
		NoError(json.Unmarshal([]byte(s.request(http.MethodPost, syncConfigPath, body, http.StatusOK)), &response))
	s.Equal(string(job.WorkflowProviderSync), response.Workflow)
	return response.ID
}

func (s *ProviderSyncAPISuite) waitForSync(id int64) provider.SyncResult {
	var status job.JobStatus
	s.Require().Eventually(func() bool {
		err := s.Pool.QueryRow(s.Ctx, "SELECT status FROM jobs WHERE id = $1", id).Scan(&status)
		return err == nil && (job.Job{Status: status}).Terminated()
	}, 8*time.Second, 25*time.Millisecond)
	body := s.request(http.MethodGet, fmt.Sprintf("/api/jobs/%d", id), "", http.StatusOK)
	s.Equal(job.JobStatusPartiallyCompleted, status, body)
	var response struct {
		Output provider.SyncResult `json:"output"`
	}
	s.Require().NoError(json.Unmarshal([]byte(body), &response))
	return response.Output
}

func (s *ProviderSyncAPISuite) file(path, data string) {
	s.exec("UPDATE data_files SET data = $2, checksum = md5($2::bytea) WHERE path = $1", path, []byte(data))
}

func (s *ProviderSyncAPISuite) exec(statement string, args ...any) {
	_, err := s.Pool.Exec(s.Ctx, statement, args...)
	s.Require().NoError(err)
}

func (s *ProviderSyncAPISuite) request(method, path, body string, status int) string {
	req, err := http.NewRequestWithContext(s.Ctx, method, s.BaseURL+path, strings.NewReader(body))
	s.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	s.Require().NoError(err)
	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	s.Require().NoError(err)
	s.Require().Equal(status, resp.StatusCode, "%s %s: %s", method, path, payload)
	return string(payload)
}
