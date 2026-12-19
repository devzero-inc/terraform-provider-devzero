package provider

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	apiv1 "github.com/devzero-inc/terraform-provider-devzero/internal/gen/api/v1"
)

var _ resource.Resource = &WorkloadOptimizationPolicyResource{}
var _ resource.ResourceWithConfigure = &WorkloadOptimizationPolicyResource{}
var _ resource.ResourceWithImportState = &WorkloadOptimizationPolicyResource{}

func NewWorkloadOptimizationPolicyResource() resource.Resource {
	return &WorkloadOptimizationPolicyResource{}
}

type WorkloadOptimizationPolicyResource struct {
	client *ClientSet
}

type WorkloadOptimizationPolicyResourceModel struct {
	Id                              types.String             `tfsdk:"id"`
	Name                            types.String             `tfsdk:"name"`
	Description                     types.String             `tfsdk:"description"`
	Disabled                        types.Bool               `tfsdk:"disabled"`
	ClusterIds                      types.List               `tfsdk:"cluster_ids"`
	NamespaceSelector               *StringSetSelectorModel  `tfsdk:"namespace_selector"`
	KindSelector                    *StringSetSelectorModel  `tfsdk:"kind_selector"`
	LabelSelector                   *LabelSelector           `tfsdk:"label_selector"`
	NamePattern                     *RegexPattern            `tfsdk:"name_pattern"`
	NamespacePattern                *RegexPattern            `tfsdk:"namespace_pattern"`
	ActionTriggers                  types.List               `tfsdk:"action_triggers"`
	CronSchedule                    types.String             `tfsdk:"cron_schedule"`
	CooldownMinutes                 types.Int32              `tfsdk:"cooldown_minutes"`
	DetectionTriggers               types.List               `tfsdk:"detection_triggers"`
	LiveMigrationEnabled            types.Bool               `tfsdk:"live_migration_enabled"`
	UseInPlaceVerticalScaling       types.Bool               `tfsdk:"use_in_place_vertical_scaling"`
	AllowInPlaceMemoryLimitDecrease types.Bool               `tfsdk:"allow_in_place_memory_limit_decrease"`
	LookbackPeriodSeconds           types.Int32              `tfsdk:"lookback_period_seconds"`
	CpuRule                         *ResourceRuleConfigModel `tfsdk:"cpu_rule"`
	MemoryRule                      *ResourceRuleConfigModel `tfsdk:"memory_rule"`
	JvmHeapRule                     *JVMHeapRuleConfigModel  `tfsdk:"jvm_heap_rule"`
	JvmCpuStartupFloorMillicores    types.Int64              `tfsdk:"jvm_cpu_startup_floor_millicores"`
	EmergencyResponse               *EmergencyResponseModel  `tfsdk:"emergency_response"`
}

type StringSetSelectorModel struct {
	In    types.List `tfsdk:"in"`
	NotIn types.List `tfsdk:"not_in"`
}

type JVMHeapRuleConfigModel struct {
	Enabled                types.Bool    `tfsdk:"enabled"`
	TargetPercentile       types.Float32 `tfsdk:"target_percentile"`
	HeadroomMultiplier     types.Float32 `tfsdk:"headroom_multiplier"`
	NonHeapOverheadPercent types.Float32 `tfsdk:"non_heap_overhead_percent"`
	NonHeapOverheadBytes   types.Int64   `tfsdk:"non_heap_overhead_bytes"`
	MinHeapBytes           types.Int64   `tfsdk:"min_heap_bytes"`
	MaxHeapBytes           types.Int64   `tfsdk:"max_heap_bytes"`
	PreferContainerSupport types.Bool    `tfsdk:"prefer_container_support"`
}

func (r *WorkloadOptimizationPolicyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workload_optimization_policy"
}

func (r *WorkloadOptimizationPolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resourceRuleConfigAttributes := func() map[string]schema.Attribute {
		return map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				Description: "Enable this resource axis rule",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"min_request": schema.Int64Attribute{
				Description: "Minimum resource request (millicores for CPU, bytes for memory/GPU)",
				Optional:    true,
			},
			"max_request": schema.Int64Attribute{
				Description: "Maximum resource request (millicores for CPU, bytes for memory/GPU)",
				Optional:    true,
			},
			"limit_multiplier": schema.Float32Attribute{
				Description: "Multiplier applied to the request to derive the resource limit",
				Optional:    true,
			},
			"limits_adjustment_enabled": schema.BoolAttribute{
				Description: "Whether to also adjust resource limits alongside requests",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"target_percentile": schema.Float32Attribute{
				Description: "Percentile of usage data used as the recommendation target (0-1)",
				Optional:    true,
			},
			"max_scale_up_percent": schema.Float32Attribute{
				Description: "Maximum percentage increase allowed in a single cycle",
				Optional:    true,
			},
			"max_scale_down_percent": schema.Float32Attribute{
				Description: "Maximum percentage decrease allowed in a single cycle",
				Optional:    true,
			},
			"limits_removal_enabled": schema.BoolAttribute{
				Description: "Actively remove limits from workloads",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"initial_request": schema.Int64Attribute{
				Description: "Baseline request the floor/ceiling percents are computed against",
				Optional:    true,
			},
			"floor_percent": schema.Int64Attribute{
				Description: "Floor for the request as a percent of initial_request (1-100)",
				Optional:    true,
			},
			"ceiling_percent": schema.Int64Attribute{
				Description: "Ceiling for the request as a percent of initial_request (1-1000)",
				Optional:    true,
			},
			"initial_limit": schema.Int64Attribute{
				Description: "Baseline limit the limit floor/ceiling percents are computed against",
				Optional:    true,
			},
			"limit_floor_percent": schema.Int64Attribute{
				Description: "Floor for the limit as a percent of initial_limit (1-100)",
				Optional:    true,
			},
			"limit_ceiling_percent": schema.Int64Attribute{
				Description: "Ceiling for the limit as a percent of initial_limit (1-1000)",
				Optional:    true,
			},
			"request_use_rss": schema.BoolAttribute{
				Description: "Memory only: size the request from RSS instead of working set",
				Optional:    true,
			},
			"limit_use_rss": schema.BoolAttribute{
				Description: "Memory only: derive the limit from an RSS-based recommendation",
				Optional:    true,
			},
		}
	}

	labelSelectorAttributes := map[string]schema.Attribute{
		"match_labels": schema.MapAttribute{
			Description: "Exact label key/value pairs that the target must match",
			Optional:    true,
			ElementType: types.StringType,
		},
		"match_expressions": schema.ListNestedAttribute{
			Description: "Advanced label selector requirements",
			Optional:    true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"key": schema.StringAttribute{
						Description: "Label key to evaluate",
						Optional:    true,
					},
					"operator": schema.StringAttribute{
						Description: "Label selection operator. One of: In, NotIn, Exists, DoesNotExist",
						Optional:    true,
					},
					"values": schema.ListAttribute{
						Description: "Values to compare against the key",
						Optional:    true,
						ElementType: types.StringType,
					},
				},
			},
		},
	}

	regexPatternAttributes := map[string]schema.Attribute{
		"pattern": schema.StringAttribute{
			Description: "Regular expression (RE2 syntax)",
			Optional:    true,
		},
		"flags": schema.StringAttribute{
			Description: "Regex flags. Supported: i (case-insensitive), m (multi-line)",
			Optional:    true,
		},
	}

	stringSetSelectorAttributes := map[string]schema.Attribute{
		"in": schema.ListAttribute{
			Description: "Values that must match (allowlist)",
			Optional:    true,
			ElementType: types.StringType,
		},
		"not_in": schema.ListAttribute{
			Description: "Values that must not match (denylist)",
			Optional:    true,
			ElementType: types.StringType,
		},
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a DevZero **WorkloadOptimizationPolicy** (MPA v2) — a self-contained policy that selects workloads by cluster, namespace, kind, label, and name pattern, then applies vertical/horizontal scaling and emergency-response settings to all matching workloads.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Unique identifier of the policy",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Human-friendly name for this policy",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Description: "Free-form description of the policy",
				Optional:    true,
				Computed:    true,
			},
			"disabled": schema.BoolAttribute{
				Description: "When true this policy is disabled and no recommendations are applied",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"cluster_ids": schema.ListAttribute{
				Description: "Clusters this policy applies to",
				Required:    true,
				ElementType: types.StringType,
			},

			// Targeting
			"namespace_selector": schema.SingleNestedAttribute{
				Description: "Filter workloads by namespace name (allowlist/denylist of exact strings)",
				Optional:    true,
				Attributes:  stringSetSelectorAttributes,
			},
			"kind_selector": schema.SingleNestedAttribute{
				Description: "Filter workloads by Kubernetes kind (allowlist/denylist of exact strings, e.g. Deployment, StatefulSet)",
				Optional:    true,
				Attributes:  stringSetSelectorAttributes,
			},
			"label_selector": schema.SingleNestedAttribute{
				Description: "Select workloads by labels",
				Optional:    true,
				Attributes:  labelSelectorAttributes,
			},
			"name_pattern": schema.SingleNestedAttribute{
				Description: "Regex applied to workload names",
				Optional:    true,
				Attributes:  regexPatternAttributes,
			},
			"namespace_pattern": schema.SingleNestedAttribute{
				Description: "Regex applied to namespace names",
				Optional:    true,
				Attributes:  regexPatternAttributes,
			},

			// Triggers
			"action_triggers": schema.ListAttribute{
				Description: "When to apply recommendations. Valid values: 'on_detection', 'on_schedule'",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(stringvalidator.OneOf("on_schedule", "on_detection")),
				},
			},
			"cron_schedule": schema.StringAttribute{
				Description: "5-field UTC cron expression. Required when action_triggers includes 'on_schedule'",
				Optional:    true,
				Computed:    true,
			},
			"cooldown_minutes": schema.Int32Attribute{
				Description: "Minimum minutes between consecutive recommendation applications",
				Optional:    true,
				Computed:    true,
			},
			"detection_triggers": schema.ListAttribute{
				Description: "Events that trigger a recommendation. Valid values: 'pod_creation', 'pod_update', 'pod_reschedule'",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Validators: []validator.List{
					listvalidator.ValueStringsAre(stringvalidator.OneOf("pod_creation", "pod_update", "pod_reschedule")),
				},
			},

			// Scheduler
			"live_migration_enabled": schema.BoolAttribute{
				Description: "Allow live pod migration (CRIU) when applying recommendations",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"use_in_place_vertical_scaling": schema.BoolAttribute{
				Description: "Use in-place pod vertical scaling instead of pod restarts",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"allow_in_place_memory_limit_decrease": schema.BoolAttribute{
				Description: "Allow decreasing memory limits during in-place vertical scaling",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			// Settings
			"lookback_period_seconds": schema.Int32Attribute{
				Description: "Metrics lookback window in seconds",
				Optional:    true,
				Computed:    true,
			},
			"cpu_rule": schema.SingleNestedAttribute{
				Description: "CPU vertical scaling rule configuration",
				Optional:    true,
				Attributes:  resourceRuleConfigAttributes(),
			},
			"memory_rule": schema.SingleNestedAttribute{
				Description: "Memory vertical scaling rule configuration",
				Optional:    true,
				Attributes:  resourceRuleConfigAttributes(),
			},
			"jvm_heap_rule": schema.SingleNestedAttribute{
				Description: "JVM heap sizing rule configuration",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Description: "Enable JVM heap optimization",
						Optional:    true,
						Computed:    true,
						Default:     booldefault.StaticBool(false),
					},
					"target_percentile": schema.Float32Attribute{
						Description: "Percentile of heap usage used as the recommendation target (0-1)",
						Optional:    true,
					},
					"headroom_multiplier": schema.Float32Attribute{
						Description: "Multiplier applied to the target heap size for headroom",
						Optional:    true,
					},
					"non_heap_overhead_percent": schema.Float32Attribute{
						Description: "Non-heap overhead as a percentage of heap size",
						Optional:    true,
					},
					"non_heap_overhead_bytes": schema.Int64Attribute{
						Description: "Fixed non-heap overhead in bytes",
						Optional:    true,
					},
					"min_heap_bytes": schema.Int64Attribute{
						Description: "Minimum heap size in bytes",
						Optional:    true,
					},
					"max_heap_bytes": schema.Int64Attribute{
						Description: "Maximum heap size in bytes",
						Optional:    true,
					},
					"prefer_container_support": schema.BoolAttribute{
						Description: "Prefer JVM container support flags over explicit -Xmx settings",
						Optional:    true,
						Computed:    true,
						Default:     booldefault.StaticBool(false),
					},
				},
			},
			"jvm_cpu_startup_floor_millicores": schema.Int64Attribute{
				Description: "Minimum CPU request during JVM startup in millicores",
				Optional:    true,
				Computed:    true,
			},
			"emergency_response": schema.SingleNestedAttribute{
				Description: "Emergency response configuration for OOM and CPU throttle events",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"oom_enabled": schema.BoolAttribute{
						Description: "React to OOM kills by increasing memory",
						Optional:    true,
						Computed:    true,
						Default:     booldefault.StaticBool(false),
					},
					"oom_memory_multiplier": schema.Float32Attribute{
						Description: "Multiplier applied to memory on OOM",
						Optional:    true,
					},
					"oom_max_reactions": schema.Int32Attribute{
						Description: "Maximum number of OOM reactions before giving up",
						Optional:    true,
					},
					"oom_cooldown_seconds": schema.Int32Attribute{
						Description: "Seconds to wait between OOM reactions",
						Optional:    true,
					},
					"cpu_throttling_enabled": schema.BoolAttribute{
						Description: "React to CPU throttling by increasing CPU request",
						Optional:    true,
						Computed:    true,
						Default:     booldefault.StaticBool(false),
					},
					"cpu_throttling_threshold": schema.Float32Attribute{
						Description: "Throttle ratio threshold that triggers a reaction (0-1)",
						Optional:    true,
					},
					"cpu_throttling_multiplier": schema.Float32Attribute{
						Description: "Multiplier applied to CPU request on throttle reaction",
						Optional:    true,
					},
				},
			},
		},
	}
}

func (r *WorkloadOptimizationPolicyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*ClientSet)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *ClientSet, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *WorkloadOptimizationPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data WorkloadOptimizationPolicyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createReq, err := data.toCreateProto(ctx, r.client.TeamId)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to build create request: %s", err))
		return
	}

	createResp, err := r.client.RecommendationClient.CreateWorkloadOptimizationPolicy(ctx, connect.NewRequest(createReq))
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create workload optimization policy: %s", err))
		return
	}
	if createResp.Msg.Policy == nil {
		resp.Diagnostics.AddError("Client Error", "Workload optimization policy not created")
		return
	}

	data.fromProto(createResp.Msg.Policy)

	tflog.Trace(ctx, "created a resource")

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkloadOptimizationPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data WorkloadOptimizationPolicyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	getResp, err := r.client.RecommendationClient.GetWorkloadOptimizationPolicy(ctx, connect.NewRequest(&apiv1.GetWorkloadOptimizationPolicyRequest{
		TeamId:   r.client.TeamId,
		PolicyId: data.Id.ValueString(),
	}))
	if err != nil {
		if connect.CodeOf(err) == connect.CodeNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to get workload optimization policy: %s", err))
		return
	}

	if getResp.Msg.Policy == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	data.fromProto(getResp.Msg.Policy)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkloadOptimizationPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data WorkloadOptimizationPolicyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read id from state (plan doesn't have it yet for updates)
	var state WorkloadOptimizationPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Id = state.Id

	updateReq, err := data.toUpdateProto(ctx, r.client.TeamId)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to build update request: %s", err))
		return
	}

	updateResp, err := r.client.RecommendationClient.UpdateWorkloadOptimizationPolicy(ctx, connect.NewRequest(updateReq))
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update workload optimization policy: %s", err))
		return
	}
	if updateResp.Msg.Policy == nil {
		resp.Diagnostics.AddError("Client Error", "Workload optimization policy not updated")
		return
	}

	policy := updateResp.Msg.Policy

	// disabled is not carried by the general update — use the dedicated toggle RPC.
	if data.Disabled.ValueBool() != state.Disabled.ValueBool() {
		toggleResp, err := r.client.RecommendationClient.ToggleWorkloadOptimizationPolicyDisabled(ctx, connect.NewRequest(&apiv1.ToggleWorkloadOptimizationPolicyDisabledRequest{
			TeamId:   r.client.TeamId,
			PolicyId: policy.Id,
			Disabled: data.Disabled.ValueBool(),
		}))
		if err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to toggle workload optimization policy disabled state: %s", err))
			return
		}
		if toggleResp.Msg.Policy != nil {
			policy = toggleResp.Msg.Policy
		} else {
			policy.Disabled = data.Disabled.ValueBool()
		}
	}

	data.fromProto(policy)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkloadOptimizationPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data WorkloadOptimizationPolicyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.RecommendationClient.DeleteWorkloadOptimizationPolicy(ctx, connect.NewRequest(&apiv1.DeleteWorkloadOptimizationPolicyRequest{
		TeamId:   r.client.TeamId,
		PolicyId: data.Id.ValueString(),
	}))
	if err != nil && connect.CodeOf(err) != connect.CodeNotFound {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete workload optimization policy: %s", err))
		return
	}
}

func (r *WorkloadOptimizationPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// ── proto → model ────────────────────────────────────────────────────────────

func (m *WorkloadOptimizationPolicyResourceModel) fromProto(p *apiv1.WorkloadOptimizationPolicyProto) {
	m.Id = types.StringValue(p.Id)
	m.Name = types.StringValue(p.Name)
	m.Description = derefStr(p.Description)
	m.Disabled = types.BoolValue(p.Disabled)
	m.ClusterIds = types.ListValueMust(types.StringType, fromStringList(p.ClusterIds))

	if len(p.Targets) > 0 {
		t := p.Targets[0]
		m.NamespaceSelector = stringSetSelectorFromProto(t.NamespaceSelector)
		m.KindSelector = stringSetSelectorFromProto(t.KindSelector)
		m.LabelSelector = labelSelectorModelFromProto(t.LabelSelector)
		m.NamePattern = regexPatternModelFromProto(t.NamePattern)
		m.NamespacePattern = regexPatternModelFromProto(t.NamespacePattern)
	} else {
		m.NamespaceSelector = nil
		m.KindSelector = nil
		m.LabelSelector = nil
		m.NamePattern = nil
		m.NamespacePattern = nil
	}

	// action triggers
	actionTriggers := make([]attr.Value, 0)
	for _, at := range p.ActionTriggers {
		switch at {
		case apiv1.ActionTrigger_ACTION_TRIGGER_ON_SCHEDULE:
			actionTriggers = append(actionTriggers, types.StringValue("on_schedule"))
		case apiv1.ActionTrigger_ACTION_TRIGGER_ON_DETECTION:
			actionTriggers = append(actionTriggers, types.StringValue("on_detection"))
		}
	}
	m.ActionTriggers = types.ListValueMust(types.StringType, actionTriggers)

	m.CronSchedule = derefStr(p.CronSchedule)
	m.CooldownMinutes = derefInt32(p.CooldownMinutes)

	// detection triggers
	detectionTriggers := make([]attr.Value, 0)
	for _, dt := range p.DetectionTriggers {
		switch dt {
		case apiv1.WorkloadDetectionTrigger_DETECTION_TRIGGER_POD_CREATION:
			detectionTriggers = append(detectionTriggers, types.StringValue("pod_creation"))
		case apiv1.WorkloadDetectionTrigger_DETECTION_TRIGGER_POD_UPDATE:
			detectionTriggers = append(detectionTriggers, types.StringValue("pod_update"))
		case apiv1.WorkloadDetectionTrigger_DETECTION_TRIGGER_POD_EVICT:
			detectionTriggers = append(detectionTriggers, types.StringValue("pod_reschedule"))
		}
	}
	m.DetectionTriggers = types.ListValueMust(types.StringType, detectionTriggers)

	m.LiveMigrationEnabled = types.BoolValue(p.LiveMigrationEnabled)
	m.UseInPlaceVerticalScaling = types.BoolValue(p.UseInPlaceVerticalScaling) //nolint:staticcheck // SA1019: kept for backwards compatibility with existing Terraform attribute
	m.AllowInPlaceMemoryLimitDecrease = types.BoolValue(p.AllowInPlaceMemoryLimitDecrease)
	m.LookbackPeriodSeconds = derefInt32(p.LookbackPeriodSeconds)

	m.CpuRule = resourceRuleConfigFromProto(p.CpuRule)
	m.MemoryRule = resourceRuleConfigFromProto(p.MemoryRule)
	m.JvmHeapRule = jvmHeapRuleFromProto(p.JvmHeapRule)
	m.JvmCpuStartupFloorMillicores = derefInt64(p.JvmCpuStartupFloorMillicores)
	m.EmergencyResponse = emergencyResponseFromProto(p.EmergencyResponse)
}

func stringSetSelectorFromProto(s *apiv1.StringSetSelector) *StringSetSelectorModel {
	if s == nil {
		return nil
	}
	m := &StringSetSelectorModel{}
	if len(s.In) == 0 {
		m.In = types.ListNull(types.StringType)
	} else {
		m.In = types.ListValueMust(types.StringType, fromStringList(s.In))
	}
	if len(s.NotIn) == 0 {
		m.NotIn = types.ListNull(types.StringType)
	} else {
		m.NotIn = types.ListValueMust(types.StringType, fromStringList(s.NotIn))
	}
	return m
}

func jvmHeapRuleFromProto(j *apiv1.JVMHeapRuleConfig) *JVMHeapRuleConfigModel {
	if j == nil || !j.Enabled {
		return nil
	}
	return &JVMHeapRuleConfigModel{
		Enabled:                types.BoolValue(j.Enabled),
		TargetPercentile:       derefFloat32(j.TargetPercentile),
		HeadroomMultiplier:     derefFloat32(j.HeadroomMultiplier),
		NonHeapOverheadPercent: derefFloat32(j.NonHeapOverheadPercent),
		NonHeapOverheadBytes:   derefInt64(j.NonHeapOverheadBytes),
		MinHeapBytes:           derefInt64(j.MinHeapBytes),
		MaxHeapBytes:           derefInt64(j.MaxHeapBytes),
		PreferContainerSupport: types.BoolValue(j.PreferContainerSupport),
	}
}

// ── model → proto ────────────────────────────────────────────────────────────

func (m *WorkloadOptimizationPolicyResourceModel) toCreateProto(ctx context.Context, teamId string) (*apiv1.CreateWorkloadOptimizationPolicyRequest, error) {
	clusterIds, err := getStringList(ctx, m.ClusterIds.Elements())
	if err != nil {
		return nil, fmt.Errorf("cluster_ids: %w", err)
	}

	namespaceSelector, err := stringSetSelectorToProto(ctx, m.NamespaceSelector)
	if err != nil {
		return nil, fmt.Errorf("namespace_selector: %w", err)
	}
	kindSelector, err := stringSetSelectorToProto(ctx, m.KindSelector)
	if err != nil {
		return nil, fmt.Errorf("kind_selector: %w", err)
	}
	labelSelector, err := m.LabelSelector.toProto(ctx)
	if err != nil {
		return nil, fmt.Errorf("label_selector: %w", err)
	}

	actionTriggers, err := getElementList(ctx, m.ActionTriggers.Elements(), actionTriggerFromString)
	if err != nil {
		return nil, fmt.Errorf("action_triggers: %w", err)
	}
	detectionTriggers, err := getElementList(ctx, m.DetectionTriggers.Elements(), detectionTriggerFromString)
	if err != nil {
		return nil, fmt.Errorf("detection_triggers: %w", err)
	}

	return &apiv1.CreateWorkloadOptimizationPolicyRequest{
		TeamId:                          teamId,
		Name:                            m.Name.ValueString(),
		Description:                     strPtr(m.Description),
		Disabled:                        m.Disabled.ValueBool(),
		ClusterIds:                      clusterIds,
		Targets:                         buildPolicyTargets(namespaceSelector, kindSelector, labelSelector, m.NamePattern.toProto(), m.NamespacePattern.toProto()),
		ActionTriggers:                  actionTriggers,
		CronSchedule:                    strPtr(m.CronSchedule),
		CooldownMinutes:                 int32Ptr(m.CooldownMinutes),
		DetectionTriggers:               detectionTriggers,
		LiveMigrationEnabled:            m.LiveMigrationEnabled.ValueBool(),
		UseInPlaceVerticalScaling:       m.UseInPlaceVerticalScaling.ValueBool(), //nolint:staticcheck // SA1019: kept for backwards compatibility with existing Terraform attribute
		AllowInPlaceMemoryLimitDecrease: m.AllowInPlaceMemoryLimitDecrease.ValueBool(),
		LookbackPeriodSeconds:           int32Ptr(m.LookbackPeriodSeconds),
		Settings:                        m.toGenericOptimizationSettings(),
	}, nil
}

func (m *WorkloadOptimizationPolicyResourceModel) toUpdateProto(ctx context.Context, teamId string) (*apiv1.UpdateWorkloadOptimizationPolicyRequest, error) {
	clusterIds, err := getStringList(ctx, m.ClusterIds.Elements())
	if err != nil {
		return nil, fmt.Errorf("cluster_ids: %w", err)
	}

	namespaceSelector, err := stringSetSelectorToProto(ctx, m.NamespaceSelector)
	if err != nil {
		return nil, fmt.Errorf("namespace_selector: %w", err)
	}
	kindSelector, err := stringSetSelectorToProto(ctx, m.KindSelector)
	if err != nil {
		return nil, fmt.Errorf("kind_selector: %w", err)
	}
	labelSelector, err := m.LabelSelector.toProto(ctx)
	if err != nil {
		return nil, fmt.Errorf("label_selector: %w", err)
	}

	actionTriggers, err := getElementList(ctx, m.ActionTriggers.Elements(), actionTriggerFromString)
	if err != nil {
		return nil, fmt.Errorf("action_triggers: %w", err)
	}
	detectionTriggers, err := getElementList(ctx, m.DetectionTriggers.Elements(), detectionTriggerFromString)
	if err != nil {
		return nil, fmt.Errorf("detection_triggers: %w", err)
	}

	return &apiv1.UpdateWorkloadOptimizationPolicyRequest{
		TeamId:                          teamId,
		PolicyId:                        m.Id.ValueString(),
		Name:                            strPtr(m.Name),
		Description:                     strPtr(m.Description),
		ClusterIds:                      clusterIds,
		Targets:                         buildPolicyTargets(namespaceSelector, kindSelector, labelSelector, m.NamePattern.toProto(), m.NamespacePattern.toProto()),
		ActionTriggers:                  actionTriggers,
		CronSchedule:                    strPtr(m.CronSchedule),
		CooldownMinutes:                 int32Ptr(m.CooldownMinutes),
		DetectionTriggers:               detectionTriggers,
		LiveMigrationEnabled:            boolPtr(m.LiveMigrationEnabled),
		UseInPlaceVerticalScaling:       boolPtr(m.UseInPlaceVerticalScaling), //nolint:staticcheck // SA1019: kept for backwards compatibility with existing Terraform attribute
		AllowInPlaceMemoryLimitDecrease: boolPtr(m.AllowInPlaceMemoryLimitDecrease),
		LookbackPeriodSeconds:           int32Ptr(m.LookbackPeriodSeconds),
		Settings:                        m.toGenericOptimizationSettings(),
	}, nil
}

func (m *WorkloadOptimizationPolicyResourceModel) toGenericOptimizationSettings() *apiv1.GenericOptimizationSettings {
	settings := &apiv1.GenericOptimizationSettings{}
	if m.CpuRule != nil {
		settings.CpuRule = m.CpuRule.toProto()
	}
	if m.MemoryRule != nil {
		settings.MemoryRule = m.MemoryRule.toProto()
	}
	settings.JvmHeapRule = jvmHeapRuleToProto(m.JvmHeapRule)
	settings.JvmCpuStartupFloorMillicores = int64Ptr(m.JvmCpuStartupFloorMillicores)
	if m.EmergencyResponse != nil {
		settings.EmergencyResponse = m.EmergencyResponse.toProto()
	}
	return settings
}

func stringSetSelectorToProto(ctx context.Context, s *StringSetSelectorModel) (*apiv1.StringSetSelector, error) {
	if s == nil {
		return nil, nil
	}
	in, err := getStringList(ctx, s.In.Elements())
	if err != nil {
		return nil, err
	}
	notIn, err := getStringList(ctx, s.NotIn.Elements())
	if err != nil {
		return nil, err
	}
	return &apiv1.StringSetSelector{
		In:    in,
		NotIn: notIn,
	}, nil
}

// buildPolicyTargets wraps selector fields into a single-element Targets slice,
// superseding the deprecated flat selector fields on create/update requests.
func buildPolicyTargets(
	namespaceSelector *apiv1.StringSetSelector,
	kindSelector *apiv1.StringSetSelector,
	labelSelector *apiv1.LabelSelector,
	namePattern *apiv1.RegexPattern,
	namespacePattern *apiv1.RegexPattern,
) []*apiv1.WorkloadOptimizationPolicyTargetProto {
	if namespaceSelector == nil && kindSelector == nil && labelSelector == nil &&
		namePattern == nil && namespacePattern == nil {
		return nil
	}
	return []*apiv1.WorkloadOptimizationPolicyTargetProto{{
		NamespaceSelector: namespaceSelector,
		KindSelector:      kindSelector,
		LabelSelector:     labelSelector,
		NamePattern:       namePattern,
		NamespacePattern:  namespacePattern,
	}}
}

func jvmHeapRuleToProto(j *JVMHeapRuleConfigModel) *apiv1.JVMHeapRuleConfig {
	if j == nil {
		return nil
	}
	return &apiv1.JVMHeapRuleConfig{
		Enabled:                j.Enabled.ValueBool(),
		TargetPercentile:       float32Ptr(j.TargetPercentile),
		HeadroomMultiplier:     float32Ptr(j.HeadroomMultiplier),
		NonHeapOverheadPercent: float32Ptr(j.NonHeapOverheadPercent),
		NonHeapOverheadBytes:   int64Ptr(j.NonHeapOverheadBytes),
		MinHeapBytes:           int64Ptr(j.MinHeapBytes),
		MaxHeapBytes:           int64Ptr(j.MaxHeapBytes),
		PreferContainerSupport: j.PreferContainerSupport.ValueBool(),
	}
}

func actionTriggerFromString(_ context.Context, value string) (apiv1.ActionTrigger, error) {
	switch value {
	case "on_schedule":
		return apiv1.ActionTrigger_ACTION_TRIGGER_ON_SCHEDULE, nil
	case "on_detection":
		return apiv1.ActionTrigger_ACTION_TRIGGER_ON_DETECTION, nil
	default:
		return apiv1.ActionTrigger_ACTION_TRIGGER_UNSPECIFIED, fmt.Errorf("invalid action trigger: %s", value)
	}
}

func detectionTriggerFromString(_ context.Context, value string) (apiv1.WorkloadDetectionTrigger, error) {
	switch value {
	case "pod_creation":
		return apiv1.WorkloadDetectionTrigger_DETECTION_TRIGGER_POD_CREATION, nil
	case "pod_update":
		return apiv1.WorkloadDetectionTrigger_DETECTION_TRIGGER_POD_UPDATE, nil
	case "pod_reschedule":
		return apiv1.WorkloadDetectionTrigger_DETECTION_TRIGGER_POD_EVICT, nil
	default:
		return apiv1.WorkloadDetectionTrigger_DETECTION_TRIGGER_UNSPECIFIED, fmt.Errorf("invalid detection trigger: %s", value)
	}
}

// ── nil-safe pointer helpers ──────────────────────────────────────────────────

func derefStr(s *string) types.String {
	if s == nil {
		return types.StringNull()
	}
	return types.StringValue(*s)
}

func derefInt32(i *int32) types.Int32 {
	if i == nil {
		return types.Int32Null()
	}
	return types.Int32Value(*i)
}

func derefInt64(i *int64) types.Int64 {
	if i == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*i)
}

func derefFloat32(f *float32) types.Float32 {
	if f == nil {
		return types.Float32Null()
	}
	return types.Float32Value(*f)
}

func strPtr(s types.String) *string {
	if s.IsNull() || s.IsUnknown() {
		return nil
	}
	v := s.ValueString()
	return &v
}

func int32Ptr(i types.Int32) *int32 {
	if i.IsNull() || i.IsUnknown() {
		return nil
	}
	v := i.ValueInt32()
	return &v
}

func int64Ptr(i types.Int64) *int64 {
	if i.IsNull() || i.IsUnknown() {
		return nil
	}
	v := i.ValueInt64()
	return &v
}

func float32Ptr(f types.Float32) *float32 {
	if f.IsNull() || f.IsUnknown() {
		return nil
	}
	v := f.ValueFloat32()
	return &v
}

func boolPtr(b types.Bool) *bool {
	if b.IsNull() || b.IsUnknown() {
		return nil
	}
	v := b.ValueBool()
	return &v
}
