package provider

import (
	"context"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	dobiss "github.com/jonaskint/terraform-provider-dobiss/internal/client"
)

var _ provider.Provider = &DobissProvider{}

func New() provider.Provider {
	return &DobissProvider{}
}

type DobissProvider struct{}

type providerModel struct {
	BaseURL            types.String `tfsdk:"base_url"`             // e.g. https://your.mydobiss.com
	JWTSecret          types.String `tfsdk:"jwt_secret"`           // from NXT admin UI
	TokenTTLSeconds    types.Int64  `tfsdk:"token_ttl_seconds"`    // default 30
	InsecureSkipVerify types.Bool   `tfsdk:"insecure_skip_verify"` // local http if needed
}

func (p *DobissProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "dobiss"
}

func (p *DobissProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerSchema()
}

func (p *DobissProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ttl := int64(30)
	if !cfg.TokenTTLSeconds.IsNull() {
		ttl = cfg.TokenTTLSeconds.ValueInt64()
	}

	client, err := dobiss.NewClient(dobiss.Config{
		BaseURL:    cfg.BaseURL.ValueString(),
		JWTSecret:  cfg.JWTSecret.ValueString(),
		TokenTTL:   time.Duration(ttl) * time.Second,
		SkipVerify: !cfg.InsecureSkipVerify.IsNull() && cfg.InsecureSkipVerify.ValueBool(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Client init error", err.Error())
		return
	}
	tflog.Info(ctx, "Dobiss client configured", map[string]interface{}{"base_url": client.BaseURL})

	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *DobissProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewOutputResource,
	}
}

func (p *DobissProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewDiscoverDataSource,
	}
}
