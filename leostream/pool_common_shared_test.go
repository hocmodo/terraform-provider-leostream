// Copyright (c) HashiCorp, Inc.

package leostream

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"gitlab.com/hocmodo/leostream-client-go"
)

// TestPoolSchemaMatchesModels verifies that the attribute types used by the
// models match the types defined in the resource schemas.
func TestPoolSchemaMatchesModels(t *testing.T) {
	ctx := context.Background()

	tests := map[string]struct {
		resource resource.Resource
		expected map[string]attr.Type
	}{
		"basic": {
			resource: NewBasicPoolResource(),
			expected: map[string]attr.Type{
				"pool_definition": types.ObjectType{AttrTypes: basicPoolDefinitionModel{}.attrTypes()},
				"provision":       types.ObjectType{AttrTypes: basicProvisionModel{}.attrTypes()},
				"pool_domain":     types.ObjectType{AttrTypes: poolDomainModel{}.attrTypes()},
			},
		},
		"aws": {
			resource: NewAwsPoolResource(),
			expected: map[string]attr.Type{
				"pool_definition": types.ObjectType{AttrTypes: awsPoolDefinitionModel{}.attrTypes()},
				"provision":       types.ObjectType{AttrTypes: awsProvisionModel{}.attrTypes()},
				"pool_domain":     types.ObjectType{AttrTypes: poolDomainModel{}.attrTypes()},
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var resp resource.SchemaResponse
			tt.resource.Schema(ctx, resource.SchemaRequest{}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("schema diagnostics: %v", resp.Diagnostics)
			}
			if diags := resp.Schema.ValidateImplementation(ctx); diags.HasError() {
				t.Fatalf("schema validation: %v", diags)
			}
			for attrName, expected := range tt.expected {
				actual := resp.Schema.Attributes[attrName].GetType()
				if !actual.Equal(expected) {
					t.Errorf("%s: schema type %s does not match model type %s", attrName, actual, expected)
				}
			}
		})
	}

	// The default objects must be valid for their types
	types.ObjectValueMust(basicPoolDefinitionModel{}.attrTypes(), basicPoolDefinitionModel{}.defaultObject())
	types.ObjectValueMust(basicProvisionModel{}.attrTypes(), basicProvisionModel{}.defaultObject())
	types.ObjectValueMust(awsPoolDefinitionModel{}.attrTypes(), awsPoolDefinitionModel{}.defaultObject())
	types.ObjectValueMust(awsProvisionModel{}.attrTypes(), awsProvisionModel{}.defaultObject())
}

// TestPoolDomainRoundTrip verifies that configured attributes are read back and
// attributes that were not configured stay null.
func TestPoolDomainRoundTrip(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	groups, _ := types.ListValueFrom(ctx, types.StringType, []string{"CN=Desktops,DC=example,DC=com"})
	plan := poolDomainModel{
		Domain_join:                     types.Int64Value(1),
		Domain_join_ou:                  types.StringValue("OU=VDI,DC=example,DC=com"),
		Domain_join_hostname_as_vm_name: types.Int64Null(),
		Domain_join_remove_on_delete:    types.Int64Null(),
		Remote_authentication_id:        types.Int64Value(3),
		Join_ad_groups:                  groups,
	}
	planObject, _ := types.ObjectValueFrom(ctx, poolDomainModel{}.attrTypes(), &plan)

	domain := poolDomainToClient(ctx, planObject, &diags)
	if domain.Remote_authentication.Domain_join_remote_authentication_id != 3 || len(domain.Pool_join_ad_groups) != 1 {
		t.Fatalf("unexpected client value: %+v", domain)
	}

	// The API returns a value for an attribute that was not configured
	domain.Domain_join_remove_on_delete = 1
	stateObject := poolDomainFromClient(ctx, planObject, domain, &diags)
	if diags.HasError() {
		t.Fatalf("diagnostics: %v", diags)
	}
	if !stateObject.Equal(planObject) {
		t.Errorf("state %s does not match plan %s", stateObject, planObject)
	}

	// A pool domain that was not configured stays null
	if !poolDomainFromClient(ctx, types.ObjectNull(poolDomainModel{}.attrTypes()), domain, &diags).IsNull() {
		t.Errorf("expected null pool domain")
	}
}

// TestTimeLimitsRoundTrip verifies that time limits are converted in both directions.
func TestTimeLimitsRoundTrip(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	plan, _ := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: poolTimeLimitModel{}.attrTypes()}, []poolTimeLimitModel{{
		Provision_time_day:       types.Int64Value(1),
		Provision_time_start:     types.StringValue("08:00"),
		Provision_time_stop:      types.StringValue("18:00"),
		Provision_time_threshold: types.Int64Value(5),
		Provision_time_max_size:  types.Int64Value(20),
	}})

	timeLimits := timeLimitsToClient(ctx, plan, &diags)
	state := timeLimitsFromClient(ctx, plan, timeLimits, &diags)
	if diags.HasError() {
		t.Fatalf("diagnostics: %v", diags)
	}
	if !state.Equal(plan) {
		t.Errorf("state %s does not match plan %s", state, plan)
	}

	// Configured as an empty list, the API omits the field
	empty, _ := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: poolTimeLimitModel{}.attrTypes()}, []poolTimeLimitModel{})
	if state := timeLimitsFromClient(ctx, empty, nil, &diags); !state.Equal(empty) {
		t.Errorf("expected empty list, got %s", state)
	}
}

// TestPoolDefinitionSharedRoundTrip verifies the shared pool definition attributes.
func TestPoolDefinitionSharedRoundTrip(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	tags, _ := types.ListValueFrom(ctx, types.StringType, []string{"gpu"})
	plan := poolDefinitionSharedModel{
		Vm_tags:                 tags,
		Vm_tags_join:            types.StringValue("O"),
		Adhoc_vms:               types.ListNull(types.Int64Type),
		Adhoc_vc_hosts:          types.ListNull(types.Int64Type),
		Adhoc_vc_clusters:       types.ListNull(types.Int64Type),
		Adhoc_vc_resource_pools: types.ListNull(types.Int64Type),
		Vm_server_distribution:  types.Int64Null(),
	}

	var def leostream.PoolDefinition
	plan.toClient(ctx, &def, &diags)
	if len(def.Vm_tags) != 1 || def.Vm_tags_join != "O" {
		t.Fatalf("unexpected client value: %+v", def)
	}

	// The API returns values for attributes that were not configured
	def.Adhoc_vms = []int64{12}
	def.Vm_server_distribution = 1
	state := plan.fromClient(ctx, &def, &diags)
	if diags.HasError() {
		t.Fatalf("diagnostics: %v", diags)
	}
	if !state.Vm_tags.Equal(tags) || !state.Vm_tags_join.Equal(plan.Vm_tags_join) {
		t.Errorf("configured attributes not read back: %+v", state)
	}
	if !state.Adhoc_vms.IsNull() || !state.Vm_server_distribution.IsNull() {
		t.Errorf("attributes that were not configured should stay null: %+v", state)
	}
}
