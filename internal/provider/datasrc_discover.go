package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	dobiss "github.com/jonaskint/terraform-provider-dobiss/internal/client"
)

var _ datasource.DataSource = &DiscoverDataSource{}

func NewDiscoverDataSource() datasource.DataSource { return &DiscoverDataSource{} }

type DiscoverDataSource struct {
	client *dobiss.Client
}

func (d *DiscoverDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "dobiss_discover"
}

func (d *DiscoverDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id":   schema.StringAttribute{Computed: true},
			"json": schema.StringAttribute{Computed: true, Description: "Raw discover payload"},
		},
	}
}

func (d *DiscoverDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	d.client = req.ProviderData.(*dobiss.Client)
}

func (d *DiscoverDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.client == nil {
		resp.Diagnostics.AddError("Not configured", "Provider client missing")
		return
	}
	out, err := d.client.Discover(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Discover failed", err.Error())
		return
	}
	b, _ := jsonMarshal(out)
	resp.State.SetAttribute(ctx, pathString("id"), types.StringValue("static"))
	resp.State.SetAttribute(ctx, pathString("json"), types.StringValue(string(b)))
}

// tiny helper to keep imports tight
func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }
func pathString(s string) path.Path     { return path.Root(s) }
