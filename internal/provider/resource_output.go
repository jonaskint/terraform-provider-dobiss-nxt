package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	dobiss "github.com/jonaskint/terraform-provider-dobiss/internal/client"
)

var _ resource.Resource = &OutputResource{}
var _ resource.ResourceWithImportState = &OutputResource{}

func NewOutputResource() resource.Resource { return &OutputResource{} }

type OutputResource struct {
	client *dobiss.Client
}

type outputModel struct {
	ID         types.String `tfsdk:"id"`
	Address    types.Int64  `tfsdk:"address"` // module or NXT address (>200 for NXT actions)
	Channel    types.Int64  `tfsdk:"channel"` // starts at 0 for module, 1 for NXT outputs
	Action     types.Int64  `tfsdk:"action"`  // 0=off,1=on,2=toggle,...
	Option1    types.Int64  `tfsdk:"option1"` // dim/volume/temp/calendar
	Option2    types.Int64  `tfsdk:"option2"` // dim softstart/source/temp period
	DelayOnS   types.Int64  `tfsdk:"delay_on_seconds"`
	DelayOffS  types.Int64  `tfsdk:"delay_off_seconds"`
	LastStatus types.String `tfsdk:"last_status"`
}

func (r *OutputResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "dobiss_output"
}

func (r *OutputResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":                schema.StringAttribute{Computed: true},
			"address":           schema.Int64Attribute{Required: true},
			"channel":           schema.Int64Attribute{Required: true},
			"action":            schema.Int64Attribute{Required: true},
			"option1":           schema.Int64Attribute{Optional: true},
			"option2":           schema.Int64Attribute{Optional: true},
			"delay_on_seconds":  schema.Int64Attribute{Optional: true},
			"delay_off_seconds": schema.Int64Attribute{Optional: true},
			"last_status":       schema.StringAttribute{Computed: true},
		},
	}
}

func (r *OutputResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.client = req.ProviderData.(*dobiss.Client)
}

func (r *OutputResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan outputModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ar := dobiss.ActionRequest{
		Address: int(plan.Address.ValueInt64()),
		Channel: int(plan.Channel.ValueInt64()),
		Action:  int(plan.Action.ValueInt64()),
	}
	if !plan.Option1.IsNull() {
		v := int(plan.Option1.ValueInt64())
		ar.Option1 = &v
	}
	if !plan.Option2.IsNull() {
		v := int(plan.Option2.ValueInt64())
		ar.Option2 = &v
	}
	if !plan.DelayOnS.IsNull() {
		v := int(plan.DelayOnS.ValueInt64())
		ar.DelayOn = &dobiss.DelayParam{Value: v, Unit: "s"}
	}
	if !plan.DelayOffS.IsNull() {
		v := int(plan.DelayOffS.ValueInt64())
		ar.DelayOff = &dobiss.DelayParam{Value: v, Unit: "s"}
	}

	out, err := r.client.DoAction(ctx, ar)
	if err != nil {
		resp.Diagnostics.AddError("Action failed", err.Error())
		return
	}

	plan.ID = types.StringValue(fmt.Sprintf("%d/%d", ar.Address, ar.Channel))
	plan.LastStatus = types.StringValue(fmt.Sprintf("%v", out.NewStatus))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *OutputResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state outputModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Fetch current status (best effort)
	val, err := r.client.StatusValue(ctx, int(state.Address.ValueInt64()), int(state.Channel.ValueInt64()))
	if err == nil {
		state.LastStatus = types.StringValue(fmt.Sprintf("%v", val))
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *OutputResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Just re-run the action with new plan
	r.Create(ctx, resource.CreateRequest{Plan: req.Plan}, &resp.CreateResponse)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *OutputResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Best-effort set OFF on delete (optional; you can choose to do nothing)
	var state outputModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, _ = r.client.DoAction(ctx, dobiss.ActionRequest{
		Address: int(state.Address.ValueInt64()),
		Channel: int(state.Channel.ValueInt64()),
		Action:  0, // off
	})
	resp.State.RemoveResource(ctx)
}

func (r *OutputResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// ID format "address/channel"
	resp.Diagnostics.Append(resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)...)
}
