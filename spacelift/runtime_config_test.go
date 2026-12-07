package spacelift

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

func testRunResourceDataWithRawConfig(t *testing.T, runtimeConfig map[string]cty.Value) *schema.ResourceData {
	t.Helper()

	return testResourceDataWithRawConfig(t, resourceRun(), map[string]cty.Value{
		"stack_id": cty.StringVal("stack-id"),
	}, runtimeConfig)
}

func testScheduledRunResourceDataWithRawConfig(t *testing.T, runtimeConfig map[string]cty.Value) *schema.ResourceData {
	t.Helper()

	return testResourceDataWithRawConfig(t, resourceScheduledRun(), map[string]cty.Value{
		"stack_id": cty.StringVal("stack-id"),
		"every":    cty.ListVal([]cty.Value{cty.StringVal("*/5 * * * *")}),
	}, runtimeConfig)
}

// testResourceDataWithRawConfig builds ResourceData for r from a shimmed
// config value, so d.GetRawConfig() returns the given attributes. Attributes
// not present in the map (and not in runtimeConfig) are null, matching how
// Terraform represents omitted fields in the raw config.
func testResourceDataWithRawConfig(t *testing.T, r *schema.Resource, attributes map[string]cty.Value, runtimeConfig map[string]cty.Value) *schema.ResourceData {
	t.Helper()

	configSchema := r.CoreConfigSchema()

	if runtimeConfig != nil {
		blockSchema := configSchema.BlockTypes["runtime_config"].Block
		blockAttrs := make(map[string]cty.Value, len(blockSchema.Attributes)+len(blockSchema.BlockTypes))
		for name, attr := range blockSchema.Attributes {
			if val, ok := runtimeConfig[name]; ok {
				blockAttrs[name] = val
			} else {
				blockAttrs[name] = cty.NullVal(attr.Type)
			}
		}
		for name, block := range blockSchema.BlockTypes {
			if val, ok := runtimeConfig[name]; ok {
				blockAttrs[name] = val
			} else {
				blockAttrs[name] = cty.NullVal(block.Block.ImpliedType())
			}
		}
		attributes["runtime_config"] = cty.ListVal([]cty.Value{cty.ObjectVal(blockAttrs)})
	}

	for name, attr := range configSchema.Attributes {
		if _, ok := attributes[name]; !ok {
			attributes[name] = cty.NullVal(attr.Type)
		}
	}
	for name, block := range configSchema.BlockTypes {
		if _, ok := attributes[name]; !ok {
			attributes[name] = cty.NullVal(block.Block.ImpliedType())
		}
	}

	configValue := cty.ObjectVal(attributes)
	diff, err := r.Diff(context.Background(), &terraform.InstanceState{}, terraform.NewResourceConfigShimmed(configValue, configSchema), nil)
	if err != nil {
		t.Fatalf("could not diff resource: %v", err)
	}
	diff.RawConfig = configValue

	d, err := schema.InternalMap(r.Schema).Data(nil, diff)
	if err != nil {
		t.Fatalf("could not build ResourceData: %v", err)
	}
	return d
}

// runtimeConfigJSONKeys marshals cfg the way the GraphQL client marshals
// mutation variables (encoding/json) and returns the top-level JSON keys, so
// tests can prove omitted hooks are absent (inherited from the stack) while
// explicitly empty hooks are sent as [].
func runtimeConfigJSONKeys(t *testing.T, cfg *structs.RuntimeConfigInput) map[string]json.RawMessage {
	t.Helper()

	encoded, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("could not marshal RuntimeConfigInput: %v", err)
	}

	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("could not unmarshal RuntimeConfigInput JSON %q: %v", encoded, err)
	}
	return decoded
}

var runtimeConfigHookJSONKeys = []string{
	"afterApply", "afterDestroy", "afterInit", "afterPerform", "afterPlan", "afterRun",
	"beforeApply", "beforeDestroy", "beforeInit", "beforePerform", "beforePlan",
}

func TestParseRuntimeConfigInput(t *testing.T) {
	t.Run("omitted runtime_config returns nil", func(t *testing.T) {
		d := testRunResourceDataWithRawConfig(t, nil)
		if got := parseRuntimeConfigInput(d, "runtime_config"); got != nil {
			t.Fatalf("expected nil, got %+v", got)
		}
	})

	t.Run("omitted hook lists stay nil when runtime_config is set", func(t *testing.T) {
		d := testRunResourceDataWithRawConfig(t, map[string]cty.Value{
			"environment": cty.SetVal([]cty.Value{
				cty.ObjectVal(map[string]cty.Value{
					"key":   cty.StringVal("PR884_TEST"),
					"value": cty.StringVal("runtime-config-present"),
				}),
			}),
		})

		got := parseRuntimeConfigInput(d, "runtime_config")
		if got == nil {
			t.Fatal("expected non-nil RuntimeConfigInput")
		}
		if got.Environment == nil || len(*got.Environment) != 1 || (*got.Environment)[0].Key != "PR884_TEST" {
			t.Fatalf("expected environment to be populated, got %+v", got.Environment)
		}

		if got.AfterApply != nil || got.AfterDestroy != nil || got.AfterInit != nil ||
			got.AfterPerform != nil || got.AfterPlan != nil || got.AfterRun != nil ||
			got.BeforeApply != nil || got.BeforeDestroy != nil || got.BeforeInit != nil ||
			got.BeforePerform != nil || got.BeforePlan != nil {
			t.Fatalf("expected all omitted hook lists to be nil, got %+v", got)
		}
	})

	t.Run("explicit empty list sends empty slice while omitted hooks stay nil", func(t *testing.T) {
		d := testRunResourceDataWithRawConfig(t, map[string]cty.Value{
			"after_apply": cty.ListValEmpty(cty.String),
			"before_plan": cty.ListValEmpty(cty.String),
			"after_plan":  cty.ListVal([]cty.Value{cty.StringVal("echo ok")}),
		})

		got := parseRuntimeConfigInput(d, "runtime_config")
		if got == nil {
			t.Fatal("expected non-nil RuntimeConfigInput")
		}
		if got.AfterApply == nil || len(*got.AfterApply) != 0 {
			t.Fatalf("expected AfterApply to be empty slice, got %+v", got.AfterApply)
		}
		if got.BeforePlan == nil || len(*got.BeforePlan) != 0 {
			t.Fatalf("expected BeforePlan to be empty slice, got %+v", got.BeforePlan)
		}
		if got.AfterPlan == nil || len(*got.AfterPlan) != 1 || (*got.AfterPlan)[0] != "echo ok" {
			t.Fatalf("expected AfterPlan to be [echo ok], got %+v", got.AfterPlan)
		}
		if got.BeforeInit != nil || got.AfterInit != nil || got.BeforeApply != nil {
			t.Fatalf("expected omitted hooks to stay nil, got %+v", got)
		}
	})

	t.Run("runtime_config with only empty hook lists is preserved", func(t *testing.T) {
		d := testRunResourceDataWithRawConfig(t, map[string]cty.Value{
			"before_init": cty.ListValEmpty(cty.String),
			"after_init":  cty.ListValEmpty(cty.String),
		})

		got := parseRuntimeConfigInput(d, "runtime_config")
		if got == nil {
			t.Fatal("expected non-nil RuntimeConfigInput when only empty hook lists are set")
		}
		if got.BeforeInit == nil || len(*got.BeforeInit) != 0 {
			t.Fatalf("expected BeforeInit to be empty slice, got %+v", got.BeforeInit)
		}
		if got.AfterInit == nil || len(*got.AfterInit) != 0 {
			t.Fatalf("expected AfterInit to be empty slice, got %+v", got.AfterInit)
		}
		if got.AfterPlan != nil || got.BeforePlan != nil || got.AfterApply != nil || got.BeforeApply != nil {
			t.Fatalf("expected omitted hooks to stay nil, got %+v", got)
		}
	})

	t.Run("environment-only runtime_config omits hooks from JSON so the run inherits stack hooks", func(t *testing.T) {
		d := testRunResourceDataWithRawConfig(t, map[string]cty.Value{
			"environment": cty.SetVal([]cty.Value{
				cty.ObjectVal(map[string]cty.Value{
					"key":   cty.StringVal("PR884_TEST"),
					"value": cty.StringVal("runtime-config-present"),
				}),
			}),
		})

		got := parseRuntimeConfigInput(d, "runtime_config")
		if got == nil {
			t.Fatal("expected non-nil RuntimeConfigInput")
		}

		keys := runtimeConfigJSONKeys(t, got)
		if _, ok := keys["environment"]; !ok {
			t.Fatalf("expected environment in JSON, got keys %v", keys)
		}
		for _, hook := range runtimeConfigHookJSONKeys {
			if _, present := keys[hook]; present {
				t.Fatalf("expected hook %q to be omitted from JSON so the run inherits it from the stack, got %s", hook, keys[hook])
			}
		}
	})

	t.Run("explicit empty hooks are sent as [] in JSON while omitted hooks stay absent", func(t *testing.T) {
		d := testRunResourceDataWithRawConfig(t, map[string]cty.Value{
			"before_init": cty.ListValEmpty(cty.String),
			"after_init":  cty.ListValEmpty(cty.String),
		})

		got := parseRuntimeConfigInput(d, "runtime_config")
		if got == nil {
			t.Fatal("expected non-nil RuntimeConfigInput when only empty hook lists are set")
		}

		keys := runtimeConfigJSONKeys(t, got)
		for _, hook := range []string{"beforeInit", "afterInit"} {
			if string(keys[hook]) != "[]" {
				t.Fatalf("expected %q to be sent as [] to override the stack hook, got %q (all keys: %v)", hook, keys[hook], keys)
			}
		}
		for _, hook := range runtimeConfigHookJSONKeys {
			if hook == "beforeInit" || hook == "afterInit" {
				continue
			}
			if _, present := keys[hook]; present {
				t.Fatalf("expected omitted hook %q to be absent from JSON, got %s", hook, keys[hook])
			}
		}
	})

	t.Run("empty runtime_config block with no attributes returns nil", func(t *testing.T) {
		d := testRunResourceDataWithRawConfig(t, map[string]cty.Value{})
		if got := parseRuntimeConfigInput(d, "runtime_config"); got != nil {
			t.Fatalf("expected nil, got %+v", got)
		}
	})
}

// spacelift_scheduled_run shares RuntimeConfigInput and
// parseRuntimeConfigInput with spacelift_run, but its runtime_config schema
// also carries the computed terraform_version/terraform_workflow_tool
// attributes. Cover it through parseScheduledRunInput, the entry point its
// create and update handlers use.
func TestParseScheduledRunRuntimeConfig(t *testing.T) {
	t.Run("environment-only runtime_config omits hooks", func(t *testing.T) {
		d := testScheduledRunResourceDataWithRawConfig(t, map[string]cty.Value{
			"environment": cty.SetVal([]cty.Value{
				cty.ObjectVal(map[string]cty.Value{
					"key":   cty.StringVal("PR884_TEST"),
					"value": cty.StringVal("runtime-config-present"),
				}),
			}),
		})

		got, err := parseScheduledRunInput(d)
		if err != nil {
			t.Fatalf("could not parse scheduled run input: %v", err)
		}
		if got.RuntimeConfig == nil {
			t.Fatal("expected non-nil RuntimeConfig")
		}
		if got.RuntimeConfig.Environment == nil || len(*got.RuntimeConfig.Environment) != 1 {
			t.Fatalf("expected environment to be populated, got %+v", got.RuntimeConfig.Environment)
		}
		if got.RuntimeConfig.BeforeInit != nil || got.RuntimeConfig.AfterInit != nil || got.RuntimeConfig.AfterPlan != nil || got.RuntimeConfig.BeforeApply != nil {
			t.Fatalf("expected omitted hooks to stay nil, got %+v", got.RuntimeConfig)
		}

		keys := runtimeConfigJSONKeys(t, got.RuntimeConfig)
		for _, hook := range runtimeConfigHookJSONKeys {
			if _, present := keys[hook]; present {
				t.Fatalf("expected hook %q to be omitted from JSON, got %s", hook, keys[hook])
			}
		}
	})

	t.Run("runtime_config with only empty hook lists is preserved", func(t *testing.T) {
		d := testScheduledRunResourceDataWithRawConfig(t, map[string]cty.Value{
			"before_init": cty.ListValEmpty(cty.String),
			"after_init":  cty.ListValEmpty(cty.String),
		})

		got, err := parseScheduledRunInput(d)
		if err != nil {
			t.Fatalf("could not parse scheduled run input: %v", err)
		}
		if got.RuntimeConfig == nil {
			t.Fatal("expected non-nil RuntimeConfig when only empty hook lists are set")
		}
		if got.RuntimeConfig.BeforeInit == nil || len(*got.RuntimeConfig.BeforeInit) != 0 {
			t.Fatalf("expected BeforeInit to be empty slice, got %+v", got.RuntimeConfig.BeforeInit)
		}
		if got.RuntimeConfig.AfterInit == nil || len(*got.RuntimeConfig.AfterInit) != 0 {
			t.Fatalf("expected AfterInit to be empty slice, got %+v", got.RuntimeConfig.AfterInit)
		}
		if got.RuntimeConfig.AfterPlan != nil || got.RuntimeConfig.BeforePlan != nil {
			t.Fatalf("expected omitted hooks to stay nil, got %+v", got.RuntimeConfig)
		}

		keys := runtimeConfigJSONKeys(t, got.RuntimeConfig)
		if string(keys["beforeInit"]) != "[]" || string(keys["afterInit"]) != "[]" {
			t.Fatalf("expected empty hooks to be sent as [] in JSON, got %v", keys)
		}
		if _, present := keys["afterPlan"]; present {
			t.Fatalf("expected omitted hook afterPlan to be absent from JSON, got %s", keys["afterPlan"])
		}
	})
}
