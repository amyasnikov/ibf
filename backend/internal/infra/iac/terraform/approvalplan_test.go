package terraform

import (
	"encoding/json"
	"testing"

	tfjson "github.com/hashicorp/terraform-json"
	"github.com/stretchr/testify/require"
)

func TestTerraformPlanDigestIgnoresUnapprovedPlanNoise(t *testing.T) {
	t.Parallel()

	first := approvalTestPlan()
	second := cloneApprovalTestPlan(t, first)
	first.Timestamp = "2026-08-16T10:00:00Z"
	second.Timestamp = "2026-08-16T10:01:00Z"
	second.Config.RootModule.ModuleCalls["main"].Source = "/different/temp/module"
	second.ResourceChanges[0].Change.Before.(map[string]any)["etag"] = "etag-b"
	second.ResourceChanges[0].Change.After.(map[string]any)["etag"] = "etag-b"
	second.ResourceChanges[0], second.ResourceChanges[1] = second.ResourceChanges[1], second.ResourceChanges[0]

	first.PlannedValues = dataStateValues("response-a")
	second.PlannedValues = dataStateValues("response-b")
	first.PriorState = &tfjson.State{FormatVersion: "1.0", Values: dataStateValues("prior-a")}
	second.PriorState = &tfjson.State{FormatVersion: "1.0", Values: dataStateValues("prior-b")}
	first.ResourceDrift = []*tfjson.ResourceChange{managedUpdate("test_item.drift", "a", "b")}
	second.ResourceDrift = []*tfjson.ResourceChange{managedUpdate("test_item.drift", "a", "c")}
	first.RelevantAttributes = []tfjson.ResourceAttribute{{Resource: "test_item.one"}}
	second.RelevantAttributes = []tfjson.ResourceAttribute{{Resource: "test_item.two"}}
	first.Checks = []tfjson.CheckResultStatic{{Status: tfjson.CheckStatusPass}}
	second.Checks = []tfjson.CheckResultStatic{{Status: tfjson.CheckStatusFail}}
	first.ResourceChanges = append(first.ResourceChanges, dataChange("data.http.target", "response-a"))
	second.ResourceChanges = append(second.ResourceChanges, dataChange("data.http.target", "response-b"))
	first.ResourceChanges = append(first.ResourceChanges, managedNoOp("test_item.noise", "computed-a"))
	second.ResourceChanges = append(second.ResourceChanges, managedNoOp("test_item.noise", "computed-b"))
	first.ResourceChanges = append(first.ResourceChanges, managedRead("test_item.read", "computed-a"))
	second.ResourceChanges = append(second.ResourceChanges, managedRead("test_item.read", "computed-b"))
	first.DeferredChanges = append(first.DeferredChanges, &tfjson.DeferredResourceChange{
		Reason: "other", ResourceChange: managedCreate("test_item.later", map[string]any{"value": "later"}),
	})
	second.DeferredChanges = append(second.DeferredChanges, &tfjson.DeferredResourceChange{
		Reason: "other", ResourceChange: managedCreate("test_item.later", map[string]any{"value": "later"}),
	})
	second.DeferredChanges[0], second.DeferredChanges[1] = second.DeferredChanges[1], second.DeferredChanges[0]

	require.Equal(t, approvalDigest(t, first), approvalDigest(t, second))
}

func TestTerraformPlanDigestRetainsMeaningfulPlanChanges(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*tfjson.Plan){
		"terraform version": func(plan *tfjson.Plan) { plan.TerraformVersion = "1.13.0" },
		"variable": func(plan *tfjson.Plan) {
			plan.Variables["region"].Value = "west"
		},
		"provider configuration": func(plan *tfjson.Plan) {
			plan.Config.ProviderConfigs["test"].Expressions["endpoint"] = constantExpression("other")
		},
		"provisioner configuration": func(plan *tfjson.Plan) {
			plan.Config.RootModule.Resources[0].Provisioners[0].Expressions["command"] =
				constantExpression("echo other")
		},
		"managed resource delta": func(plan *tfjson.Plan) {
			plan.ResourceChanges[0].Change.After.(map[string]any)["name"] = "other"
		},
		"output delta": func(plan *tfjson.Plan) {
			plan.OutputChanges["result"].After = "other"
		},
		"deferred change": func(plan *tfjson.Plan) {
			plan.DeferredChanges[0].Reason = "other reason"
		},
		"action invocation": func(plan *tfjson.Plan) {
			plan.ActionInvocations[0].ConfigValues = map[string]any{"command": "other"}
		},
		"completeness": func(plan *tfjson.Plan) {
			complete := false
			plan.Complete = &complete
		},
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			first := approvalTestPlan()
			second := cloneApprovalTestPlan(t, first)
			mutate(second)
			require.NotEqual(t, approvalDigest(t, first), approvalDigest(t, second))
		})
	}
}

func TestTerraformPlanDigestAlwaysIgnoresDataResources(t *testing.T) {
	t.Parallel()

	first := approvalTestPlan()
	second := cloneApprovalTestPlan(t, first)
	first.Config.ProviderConfigs["test"].Expressions["endpoint"] =
		referenceExpression("data.http.target.response_body")
	second.Config.ProviderConfigs["test"].Expressions["endpoint"] =
		referenceExpression("data.http.target.response_body")
	first.Config.RootModule.Resources[0].Provisioners[0].Expressions["command"] =
		referenceExpression("data.http.target.response_body")
	second.Config.RootModule.Resources[0].Provisioners[0].Expressions["command"] =
		referenceExpression("data.http.target.response_body")
	first.ResourceChanges = append(first.ResourceChanges, dataChange("data.http.target", "response-a"))
	second.ResourceChanges = append(second.ResourceChanges, dataChange("data.http.target", "response-b"))
	first.PlannedValues = dataStateValues("response-a")
	second.PlannedValues = dataStateValues("response-b")

	require.Equal(t, approvalDigest(t, first), approvalDigest(t, second))
}

func TestTerraformPlanDigestPreservesPathsAndOrderedLists(t *testing.T) {
	t.Parallel()

	t.Run("resource path", func(t *testing.T) {
		first := approvalTestPlan()
		second := cloneApprovalTestPlan(t, first)
		first.ResourceChanges = append(
			first.ResourceChanges,
			managedCreate("test_item.path", map[string]any{"path": "/tmp/a"}),
		)
		second.ResourceChanges = append(
			second.ResourceChanges,
			managedCreate("test_item.path", map[string]any{"path": "/tmp/b"}),
		)
		require.NotEqual(t, approvalDigest(t, first), approvalDigest(t, second))
	})

	t.Run("remote module source", func(t *testing.T) {
		first := approvalTestPlan()
		second := cloneApprovalTestPlan(t, first)
		first.Config.RootModule.ModuleCalls["main"].Source = "hashicorp/consul/aws"
		second.Config.RootModule.ModuleCalls["main"].Source = "hashicorp/vault/aws"
		require.NotEqual(t, approvalDigest(t, first), approvalDigest(t, second))
	})

	t.Run("relative module source", func(t *testing.T) {
		first := approvalTestPlan()
		second := cloneApprovalTestPlan(t, first)
		first.Config.RootModule.ModuleCalls["main"].Source = "./modules/one"
		second.Config.RootModule.ModuleCalls["main"].Source = "./modules/two"
		require.NotEqual(t, approvalDigest(t, first), approvalDigest(t, second))
	})

	t.Run("provider list order", func(t *testing.T) {
		first := approvalTestPlan()
		second := cloneApprovalTestPlan(t, first)
		first.ResourceChanges[0].Change.After.(map[string]any)["rules"] = []any{"a", "b"}
		second.ResourceChanges[0].Change.After.(map[string]any)["rules"] = []any{"b", "a"}
		require.NotEqual(t, approvalDigest(t, first), approvalDigest(t, second))
	})
}

func TestTerraformPlanDigestRetainsEveryActionShape(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		first  *tfjson.ResourceChange
		second *tfjson.ResourceChange
	}{
		"create": {
			managedCreate("test_item.action", map[string]any{"value": "a"}),
			managedCreate("test_item.action", map[string]any{"value": "b"}),
		},
		"update": {
			managedUpdate("test_item.action", "a", "b"),
			managedUpdate("test_item.action", "a", "c"),
		},
		"replace": {
			managedReplace("test_item.action", "a", "b"),
			managedReplace("test_item.action", "a", "c"),
		},
		"delete": {
			managedDelete("test_item.action", map[string]any{"value": "a"}),
			managedDelete("test_item.action", map[string]any{"value": "b"}),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			first, second := approvalTestPlan(), approvalTestPlan()
			first.ResourceChanges = []*tfjson.ResourceChange{test.first}
			second.ResourceChanges = []*tfjson.ResourceChange{test.second}
			require.NotEqual(t, approvalDigest(t, first), approvalDigest(t, second))
		})
	}

	t.Run("metadata", func(t *testing.T) {
		first := approvalTestPlan()
		second := cloneApprovalTestPlan(t, first)
		second.ResourceChanges[0].Change.ReplacePaths = []any{[]any{"name"}}
		second.ResourceChanges[0].Change.BeforeIdentity = map[string]any{"id": "old"}
		second.ResourceChanges[0].Change.AfterIdentity = map[string]any{"id": "new"}
		require.NotEqual(t, approvalDigest(t, first), approvalDigest(t, second))
	})
}

func approvalTestPlan() *tfjson.Plan {
	complete := true
	return &tfjson.Plan{
		FormatVersion:    "1.2",
		TerraformVersion: "1.12.2",
		Variables: map[string]*tfjson.PlanVariable{
			"region": {Value: "east"},
		},
		Complete: &complete,
		Config: &tfjson.Config{
			ProviderConfigs: map[string]*tfjson.ProviderConfig{
				"test": {Name: "test", Expressions: map[string]*tfjson.Expression{
					"endpoint": constantExpression("stable"),
				}},
			},
			RootModule: &tfjson.ConfigModule{
				Resources: []*tfjson.ConfigResource{{
					Address: "test_item.one",
					Provisioners: []*tfjson.ConfigProvisioner{{
						Type: "local-exec", Expressions: map[string]*tfjson.Expression{
							"command": constantExpression("echo stable"),
						},
					}},
				}},
				ModuleCalls: map[string]*tfjson.ModuleCall{
					"main": {Source: "/tmp/materialized/module", Module: &tfjson.ConfigModule{}},
				},
			},
		},
		ResourceChanges: []*tfjson.ResourceChange{
			{
				Address: "module.main.test_item.one", ModuleAddress: "module.main",
				Mode: tfjson.ManagedResourceMode, Type: "test_item", Name: "one",
				ProviderName: "registry.example/test", Change: &tfjson.Change{
					Actions: tfjson.Actions{tfjson.ActionUpdate},
					Before:  map[string]any{"name": "old", "etag": "etag-a"},
					After:   map[string]any{"name": "new", "etag": "etag-a"},
				},
			},
			managedCreate("test_item.two", map[string]any{"name": "created"}),
		},
		DeferredChanges: []*tfjson.DeferredResourceChange{{
			Reason: "instance count unknown", ResourceChange: managedUpdate("test_item.deferred", "a", "b"),
		}},
		OutputChanges: map[string]*tfjson.Change{
			"result": {Actions: tfjson.Actions{tfjson.ActionUpdate}, Before: "old", After: "new"},
		},
		ActionInvocations: []*tfjson.ActionInvocation{{
			Address: "action.test.run", Type: "test_action", Name: "run",
			ConfigValues: map[string]any{"command": "stable"},
		}},
	}
}

func managedCreate(address string, after map[string]any) *tfjson.ResourceChange {
	return &tfjson.ResourceChange{
		Address: address, Mode: tfjson.ManagedResourceMode, Type: "test_item", Name: "item",
		Change: &tfjson.Change{Actions: tfjson.Actions{tfjson.ActionCreate}, After: after},
	}
}

func managedUpdate(address, before, after string) *tfjson.ResourceChange {
	return &tfjson.ResourceChange{
		Address: address, Mode: tfjson.ManagedResourceMode, Type: "test_item", Name: "item",
		Change: &tfjson.Change{
			Actions: tfjson.Actions{tfjson.ActionUpdate},
			Before:  map[string]any{"value": before}, After: map[string]any{"value": after},
		},
	}
}

func managedReplace(address, before, after string) *tfjson.ResourceChange {
	change := managedUpdate(address, before, after)
	change.Change.Actions = tfjson.Actions{tfjson.ActionDelete, tfjson.ActionCreate}
	return change
}

func managedDelete(address string, before map[string]any) *tfjson.ResourceChange {
	return &tfjson.ResourceChange{
		Address: address, Mode: tfjson.ManagedResourceMode, Type: "test_item", Name: "item",
		Change: &tfjson.Change{Actions: tfjson.Actions{tfjson.ActionDelete}, Before: before},
	}
}

func managedNoOp(address, value string) *tfjson.ResourceChange {
	return &tfjson.ResourceChange{
		Address: address, Mode: tfjson.ManagedResourceMode, Type: "test_item", Name: "item",
		Change: &tfjson.Change{
			Actions: tfjson.Actions{tfjson.ActionNoop},
			Before:  map[string]any{"value": value}, After: map[string]any{"value": value},
		},
	}
}

func managedRead(address, value string) *tfjson.ResourceChange {
	return &tfjson.ResourceChange{
		Address: address, Mode: tfjson.ManagedResourceMode, Type: "test_item", Name: "item",
		Change: &tfjson.Change{
			Actions: tfjson.Actions{tfjson.ActionRead}, After: map[string]any{"value": value},
		},
	}
}

func dataChange(address, value string) *tfjson.ResourceChange {
	return &tfjson.ResourceChange{
		Address: address, Mode: tfjson.DataResourceMode, Type: "http", Name: "target",
		Change: &tfjson.Change{
			Actions: tfjson.Actions{tfjson.ActionUpdate},
			Before:  map[string]any{"response_body": "old"}, After: map[string]any{"response_body": value},
		},
	}
}

func dataStateValues(value string) *tfjson.StateValues {
	return &tfjson.StateValues{RootModule: &tfjson.StateModule{Resources: []*tfjson.StateResource{{
		Address: "data.http.target", Mode: tfjson.DataResourceMode, Type: "http", Name: "target",
		AttributeValues: map[string]any{"response_body": value},
	}}}}
}

func constantExpression(value any) *tfjson.Expression {
	return &tfjson.Expression{ExpressionData: &tfjson.ExpressionData{ConstantValue: value}}
}

func referenceExpression(reference string) *tfjson.Expression {
	return &tfjson.Expression{ExpressionData: &tfjson.ExpressionData{
		ConstantValue: tfjson.UnknownConstantValue, References: []string{reference},
	}}
}

func cloneApprovalTestPlan(t *testing.T, plan *tfjson.Plan) *tfjson.Plan {
	t.Helper()
	data, err := json.Marshal(plan)
	require.NoError(t, err)
	var clone tfjson.Plan
	clone.UseJSONNumber(true)
	require.NoError(t, json.Unmarshal(data, &clone))
	return &clone
}

func approvalDigest(t *testing.T, plan *tfjson.Plan) []byte {
	t.Helper()
	digest, err := terraformPlanDigest(plan)
	require.NoError(t, err)
	return digest
}
