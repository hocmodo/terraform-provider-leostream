// Copyright (c) HashiCorp, Inc.

package leostream

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"gitlab.com/hocmodo/leostream-client-go"
)

// The attributes in this file are shared between pool resources. They are all
// Optional without Computed: when they are not configured they stay null and
// the value returned by the Leostream API is ignored. This avoids inconsistent
// results caused by API defaults that the provider does not know about.

// int64IfSet returns the API value, or null when the prior value was null.
func int64IfSet(prior types.Int64, value int64) types.Int64 {
	if prior.IsNull() {
		return types.Int64Null()
	}
	return types.Int64Value(value)
}

// stringIfSet returns the API value, or null when the prior value was null.
func stringIfSet(prior types.String, value string) types.String {
	if prior.IsNull() {
		return types.StringNull()
	}
	return types.StringValue(value)
}

// listIfSet returns the API values as a list, or null when the prior value was null.
func listIfSet[T any](ctx context.Context, prior types.List, elemType attr.Type, values []T, diags *diag.Diagnostics) types.List {
	if prior.IsNull() {
		return types.ListNull(elemType)
	}
	if values == nil {
		values = []T{}
	}
	list, d := types.ListValueFrom(ctx, elemType, values)
	diags.Append(d...)
	return list
}

// listElements converts a list from the plan into a slice, ignoring null and unknown lists.
func listElements[T any](ctx context.Context, list types.List, diags *diag.Diagnostics) []T {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var values []T
	diags.Append(list.ElementsAs(ctx, &values, false)...)
	return values
}

// objectAs decodes an object from the plan or state into target, ignoring null and unknown objects.
func objectAs(ctx context.Context, object types.Object, target any, diags *diag.Diagnostics) {
	if object.IsNull() || object.IsUnknown() {
		return
	}
	diags.Append(object.As(ctx, target, basetypes.ObjectAsOptions{})...)
}

// Pool definition attributes shared by all pool types

func poolDefinitionSharedSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"vm_tags": schema.ListAttribute{
			Description: "List of tags defining this pool (restrict_by is 'T').",
			ElementType: types.StringType,
			Optional:    true,
		},
		"vm_tags_join": schema.StringAttribute{
			Description: `A or O: How do the tags get joined:
			A = And
			O = Or
			`,
			Optional: true,
		},
		"adhoc_vms": schema.ListAttribute{
			Description: "List of desktop IDs selected from the parent pool (restrict_by is 'H').",
			ElementType: types.Int64Type,
			Optional:    true,
		},
		"adhoc_vc_hosts": schema.ListAttribute{
			Description: "List of vSphere host IDs defining this pool (restrict_by is 'E').",
			ElementType: types.Int64Type,
			Optional:    true,
		},
		"adhoc_vc_clusters": schema.ListAttribute{
			Description: "List of vSphere cluster IDs defining this pool (restrict_by is 'L').",
			ElementType: types.Int64Type,
			Optional:    true,
		},
		"adhoc_vc_resource_pools": schema.ListAttribute{
			Description: "List of vSphere resource pool IDs defining this pool (restrict_by is 'V').",
			ElementType: types.Int64Type,
			Optional:    true,
		},
		"vm_server_distribution": schema.Int64Attribute{
			Description: "0 or 1: A boolean field indicating if desktops are distributed evenly across servers.",
			Optional:    true,
		},
	}
}

func poolDefinitionSharedAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"vm_tags":                 types.ListType{ElemType: types.StringType},
		"vm_tags_join":            types.StringType,
		"adhoc_vms":               types.ListType{ElemType: types.Int64Type},
		"adhoc_vc_hosts":          types.ListType{ElemType: types.Int64Type},
		"adhoc_vc_clusters":       types.ListType{ElemType: types.Int64Type},
		"adhoc_vc_resource_pools": types.ListType{ElemType: types.Int64Type},
		"vm_server_distribution":  types.Int64Type,
	}
}

func poolDefinitionSharedDefaults() map[string]attr.Value {
	return map[string]attr.Value{
		"vm_tags":                 types.ListNull(types.StringType),
		"vm_tags_join":            types.StringNull(),
		"adhoc_vms":               types.ListNull(types.Int64Type),
		"adhoc_vc_hosts":          types.ListNull(types.Int64Type),
		"adhoc_vc_clusters":       types.ListNull(types.Int64Type),
		"adhoc_vc_resource_pools": types.ListNull(types.Int64Type),
		"vm_server_distribution":  types.Int64Null(),
	}
}

// mergeAttrs returns a new map with the entries of both maps.
func mergeAttrs[V any](base map[string]V, extra map[string]V) map[string]V {
	merged := make(map[string]V, len(base)+len(extra))
	for k, v := range base {
		merged[k] = v
	}
	for k, v := range extra {
		merged[k] = v
	}
	return merged
}

// Provision time limits

type poolTimeLimitModel struct {
	Provision_time_day       types.Int64  `tfsdk:"provision_time_day"`
	Provision_time_start     types.String `tfsdk:"provision_time_start"`
	Provision_time_stop      types.String `tfsdk:"provision_time_stop"`
	Provision_time_threshold types.Int64  `tfsdk:"provision_time_threshold"`
	Provision_time_max_size  types.Int64  `tfsdk:"provision_time_max_size"`
}

func (o poolTimeLimitModel) attrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"provision_time_day":       types.Int64Type,
		"provision_time_start":     types.StringType,
		"provision_time_stop":      types.StringType,
		"provision_time_threshold": types.Int64Type,
		"provision_time_max_size":  types.Int64Type,
	}
}

func poolTimeLimitsSchema() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Description: "Time-based provisioning limits, overriding provision_threshold and provision_max during the given time window.",
		Optional:    true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"provision_time_day": schema.Int64Attribute{
					Description: "Day of the week the time window applies to, as used by the Leostream API.",
					Required:    true,
				},
				"provision_time_start": schema.StringAttribute{
					Description: "Start time of the window, e.g. 08:00.",
					Required:    true,
				},
				"provision_time_stop": schema.StringAttribute{
					Description: "Stop time of the window, e.g. 18:00.",
					Required:    true,
				},
				"provision_time_threshold": schema.Int64Attribute{
					Description: "Minimum number of available desktops during the window before provisioning is triggered.",
					Required:    true,
				},
				"provision_time_max_size": schema.Int64Attribute{
					Description: "Maximum pool size during the window.",
					Required:    true,
				},
			},
		},
	}
}

func timeLimitsToClient(ctx context.Context, list types.List, diags *diag.Diagnostics) *[]leostream.PoolTimeLimits {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	timeLimits := []leostream.PoolTimeLimits{}
	for _, tl := range listElements[poolTimeLimitModel](ctx, list, diags) {
		timeLimits = append(timeLimits, leostream.PoolTimeLimits{
			Provision_time_day:       tl.Provision_time_day.ValueInt64(),
			Provision_time_start:     tl.Provision_time_start.ValueString(),
			Provision_time_stop:      tl.Provision_time_stop.ValueString(),
			Provision_time_threshold: tl.Provision_time_threshold.ValueInt64(),
			Provision_time_max_size:  tl.Provision_time_max_size.ValueInt64(),
		})
	}
	return &timeLimits
}

func timeLimitsFromClient(ctx context.Context, prior types.List, timeLimits *[]leostream.PoolTimeLimits, diags *diag.Diagnostics) types.List {
	var models []poolTimeLimitModel
	if timeLimits != nil {
		for _, tl := range *timeLimits {
			models = append(models, poolTimeLimitModel{
				Provision_time_day:       types.Int64Value(tl.Provision_time_day),
				Provision_time_start:     types.StringValue(tl.Provision_time_start),
				Provision_time_stop:      types.StringValue(tl.Provision_time_stop),
				Provision_time_threshold: types.Int64Value(tl.Provision_time_threshold),
				Provision_time_max_size:  types.Int64Value(tl.Provision_time_max_size),
			})
		}
	}
	return listIfSet(ctx, prior, types.ObjectType{AttrTypes: poolTimeLimitModel{}.attrTypes()}, models, diags)
}

// Pool domain (Active Directory join)

type poolDomainModel struct {
	Domain_join                     types.Int64  `tfsdk:"domain_join"`
	Domain_join_ou                  types.String `tfsdk:"domain_join_ou"`
	Domain_join_hostname_as_vm_name types.Int64  `tfsdk:"domain_join_hostname_as_vm_name"`
	Domain_join_remove_on_delete    types.Int64  `tfsdk:"domain_join_remove_on_delete"`
	Remote_authentication_id        types.Int64  `tfsdk:"remote_authentication_id"`
	Join_ad_groups                  types.List   `tfsdk:"join_ad_groups"`
}

func (o poolDomainModel) attrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"domain_join":                     types.Int64Type,
		"domain_join_ou":                  types.StringType,
		"domain_join_hostname_as_vm_name": types.Int64Type,
		"domain_join_remove_on_delete":    types.Int64Type,
		"remote_authentication_id":        types.Int64Type,
		"join_ad_groups":                  types.ListType{ElemType: types.StringType},
	}
}

func poolDomainSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Description: "Container for parameters related to joining provisioned desktops to an Active Directory domain.",
		Optional:    true,
		Attributes: map[string]schema.Attribute{
			"domain_join": schema.Int64Attribute{
				Description: "0 or 1: Join newly-provisioned desktops to a domain.",
				Optional:    true,
			},
			"domain_join_ou": schema.StringAttribute{
				Description: "Organizational unit to place the desktops in.",
				Optional:    true,
			},
			"domain_join_hostname_as_vm_name": schema.Int64Attribute{
				Description: "0 or 1: Use the VM name as the hostname of the desktop.",
				Optional:    true,
			},
			"domain_join_remove_on_delete": schema.Int64Attribute{
				Description: "0 or 1: Remove the computer object from the domain when the desktop is deleted.",
				Optional:    true,
			},
			"remote_authentication_id": schema.Int64Attribute{
				Description: "ID of the authentication server used to join the domain.",
				Optional:    true,
			},
			"join_ad_groups": schema.ListAttribute{
				Description: "Distinguished names of the Active Directory groups the desktops are added to.",
				ElementType: types.StringType,
				Optional:    true,
			},
		},
	}
}

func poolDomainToClient(ctx context.Context, object types.Object, diags *diag.Diagnostics) *leostream.PoolDomain {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}
	var plan poolDomainModel
	objectAs(ctx, object, &plan, diags)

	domain := leostream.PoolDomain{
		Domain_join:                     plan.Domain_join.ValueInt64(),
		Domain_join_ou:                  plan.Domain_join_ou.ValueString(),
		Domain_join_hostname_as_vm_name: plan.Domain_join_hostname_as_vm_name.ValueInt64(),
		Domain_join_remove_on_delete:    plan.Domain_join_remove_on_delete.ValueInt64(),
		Remote_authentication: leostream.PoolRemoteAuthentication{
			Domain_join_remote_authentication_id: plan.Remote_authentication_id.ValueInt64(),
		},
	}
	for _, groupDN := range listElements[string](ctx, plan.Join_ad_groups, diags) {
		domain.Pool_join_ad_groups = append(domain.Pool_join_ad_groups, leostream.PoolJoinAdGroups{Group_dn: groupDN})
	}
	return &domain
}

func poolDomainFromClient(ctx context.Context, prior types.Object, domain *leostream.PoolDomain, diags *diag.Diagnostics) types.Object {
	if prior.IsNull() || prior.IsUnknown() {
		return types.ObjectNull(poolDomainModel{}.attrTypes())
	}
	var priorDomain poolDomainModel
	objectAs(ctx, prior, &priorDomain, diags)

	if domain == nil {
		domain = &leostream.PoolDomain{}
	}
	var groupDNs []string
	for _, group := range domain.Pool_join_ad_groups {
		groupDNs = append(groupDNs, group.Group_dn)
	}

	state := poolDomainModel{
		Domain_join:                     int64IfSet(priorDomain.Domain_join, domain.Domain_join),
		Domain_join_ou:                  stringIfSet(priorDomain.Domain_join_ou, domain.Domain_join_ou),
		Domain_join_hostname_as_vm_name: int64IfSet(priorDomain.Domain_join_hostname_as_vm_name, domain.Domain_join_hostname_as_vm_name),
		Domain_join_remove_on_delete:    int64IfSet(priorDomain.Domain_join_remove_on_delete, domain.Domain_join_remove_on_delete),
		Remote_authentication_id:        int64IfSet(priorDomain.Remote_authentication_id, domain.Remote_authentication.Domain_join_remote_authentication_id),
		Join_ad_groups:                  listIfSet(ctx, priorDomain.Join_ad_groups, types.StringType, groupDNs, diags),
	}
	object, d := types.ObjectValueFrom(ctx, poolDomainModel{}.attrTypes(), &state)
	diags.Append(d...)
	return object
}

// AWS provisioning actions

type provisioningActionModel struct {
	Prov_action_action     types.String `tfsdk:"prov_action_action"`
	Prov_action_wait_unit  types.String `tfsdk:"prov_action_wait_unit"`
	Prov_action_wait_value types.Int64  `tfsdk:"prov_action_wait_value"`
}

func (o provisioningActionModel) attrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"prov_action_action":     types.StringType,
		"prov_action_wait_unit":  types.StringType,
		"prov_action_wait_value": types.Int64Type,
	}
}

func provisioningActionsSchema() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Description: "Actions the Connection Broker performs on newly-provisioned instances, in order.",
		Optional:    true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"prov_action_action": schema.StringAttribute{
					Description: "The action to perform, as used by the Leostream API.",
					Required:    true,
				},
				"prov_action_wait_unit": schema.StringAttribute{
					Description: "Unit of the wait time before the action is performed.",
					Required:    true,
				},
				"prov_action_wait_value": schema.Int64Attribute{
					Description: "Wait time before the action is performed.",
					Required:    true,
				},
			},
		},
	}
}

func provisioningActionsToClient(ctx context.Context, list types.List, diags *diag.Diagnostics) []leostream.ProvisioningActions {
	var actions []leostream.ProvisioningActions
	for _, action := range listElements[provisioningActionModel](ctx, list, diags) {
		actions = append(actions, leostream.ProvisioningActions{
			Prov_action_action:     action.Prov_action_action.ValueString(),
			Prov_action_wait_unit:  action.Prov_action_wait_unit.ValueString(),
			Prov_action_wait_value: action.Prov_action_wait_value.ValueInt64(),
		})
	}
	return actions
}

func provisioningActionsFromClient(ctx context.Context, prior types.List, actions []leostream.ProvisioningActions, diags *diag.Diagnostics) types.List {
	var models []provisioningActionModel
	for _, action := range actions {
		models = append(models, provisioningActionModel{
			Prov_action_action:     types.StringValue(action.Prov_action_action),
			Prov_action_wait_unit:  types.StringValue(action.Prov_action_wait_unit),
			Prov_action_wait_value: types.Int64Value(action.Prov_action_wait_value),
		})
	}
	return listIfSet(ctx, prior, types.ObjectType{AttrTypes: provisioningActionModel{}.attrTypes()}, models, diags)
}

// poolDefinitionSharedModel holds the pool definition attributes shared by all pool types.
type poolDefinitionSharedModel struct {
	Vm_tags                 types.List
	Vm_tags_join            types.String
	Adhoc_vms               types.List
	Adhoc_vc_hosts          types.List
	Adhoc_vc_clusters       types.List
	Adhoc_vc_resource_pools types.List
	Vm_server_distribution  types.Int64
}

func (o poolDefinitionSharedModel) toClient(ctx context.Context, def *leostream.PoolDefinition, diags *diag.Diagnostics) {
	def.Vm_tags = listElements[string](ctx, o.Vm_tags, diags)
	def.Vm_tags_join = o.Vm_tags_join.ValueString()
	def.Adhoc_vms = listElements[int64](ctx, o.Adhoc_vms, diags)
	def.Adhoc_vc_hosts = listElements[int64](ctx, o.Adhoc_vc_hosts, diags)
	def.Adhoc_vc_clusters = listElements[int64](ctx, o.Adhoc_vc_clusters, diags)
	def.Adhoc_vc_resource_pools = listElements[int64](ctx, o.Adhoc_vc_resource_pools, diags)
	def.Vm_server_distribution = o.Vm_server_distribution.ValueInt64()
}

func (o poolDefinitionSharedModel) fromClient(ctx context.Context, def *leostream.PoolDefinition, diags *diag.Diagnostics) poolDefinitionSharedModel {
	return poolDefinitionSharedModel{
		Vm_tags:                 listIfSet(ctx, o.Vm_tags, types.StringType, def.Vm_tags, diags),
		Vm_tags_join:            stringIfSet(o.Vm_tags_join, def.Vm_tags_join),
		Adhoc_vms:               listIfSet(ctx, o.Adhoc_vms, types.Int64Type, def.Adhoc_vms, diags),
		Adhoc_vc_hosts:          listIfSet(ctx, o.Adhoc_vc_hosts, types.Int64Type, def.Adhoc_vc_hosts, diags),
		Adhoc_vc_clusters:       listIfSet(ctx, o.Adhoc_vc_clusters, types.Int64Type, def.Adhoc_vc_clusters, diags),
		Adhoc_vc_resource_pools: listIfSet(ctx, o.Adhoc_vc_resource_pools, types.Int64Type, def.Adhoc_vc_resource_pools, diags),
		Vm_server_distribution:  int64IfSet(o.Vm_server_distribution, def.Vm_server_distribution),
	}
}

// addSharedPoolSchema adds the attributes shared by all pool types to a pool resource schema.
func addSharedPoolSchema(s *schema.Schema) {
	poolDefinition := s.Attributes["pool_definition"].(schema.SingleNestedAttribute)
	for name, attribute := range poolDefinitionSharedSchema() {
		poolDefinition.Attributes[name] = attribute
	}

	provision := s.Attributes["provision"].(schema.SingleNestedAttribute)
	provision.Attributes["time_limits"] = poolTimeLimitsSchema()

	s.Attributes["pool_domain"] = poolDomainSchema()
}
