package plugin

import (
	"context"
	"testing"

	"github.com/rs/zerolog"
	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/rshade/finfocus-plugin-gcp-public/internal/pricing"
)

func newTestPlugin(t *testing.T) *GCPPublicPlugin {
	t.Helper()
	client, err := pricing.NewClient(zerolog.Nop())
	require.NoError(t, err)
	return NewGCPPublicPlugin(client)
}

// sampleFreeResource is the first entry of the free resource table, so tests
// and the conformance suite never name a type the table doesn't hold.
func sampleFreeResource(t *testing.T) pricing.FreeResource {
	t.Helper()
	free := pricing.FreeResources()
	require.NotEmpty(t, free)
	return free[0]
}

func descriptor(provider, resourceType string) *pbc.ResourceDescriptor {
	return &pbc.ResourceDescriptor{
		Provider:     provider,
		ResourceType: resourceType,
		Region:       "us-central1",
	}
}

func TestInfo_ReportsPluginIdentity(t *testing.T) {
	info := Info("1.2.3")

	assert.Equal(t, "gcp-public", info.Name)
	assert.Equal(t, newTestPlugin(t).Name(), info.Name)
	assert.Equal(t, "1.2.3", info.Version)
	assert.Equal(t, pluginsdk.SpecVersion, info.SpecVersion)
	assert.Equal(t, []string{"gcp"}, info.Providers)
	assert.Equal(t,
		[]pbc.PluginCapability{pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS},
		info.Capabilities)
}

func TestSupports_MissingResource_ReturnsInvalidArgument(t *testing.T) {
	for _, req := range []*pbc.SupportsRequest{nil, {}} {
		_, err := newTestPlugin(t).Supports(context.Background(), req)
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	}
}

func TestSupports_UnsupportedResource_ReturnsFalseWithReason(t *testing.T) {
	tests := []struct {
		name         string
		provider     string
		resourceType string
		reason       string
	}{
		{"compute token", "gcp", "gcp:compute/instance:Instance", "Compute Engine pricing isn't available yet"},
		{"compute canonical", "gcp", "compute/instance", "Compute Engine pricing isn't available yet"},
		{"storage token", "gcp", "gcp:storage/bucket:Bucket", "Cloud Storage pricing isn't available yet"},
		{"storage canonical", "gcp", "storage/bucket", "Cloud Storage pricing isn't available yet"},
		{
			"sql token", "gcp", "gcp:sql/databaseInstance:DatabaseInstance",
			"Cloud SQL pricing isn't available yet",
		},
		{"sql canonical", "gcp", "sql/databaseInstance", "Cloud SQL pricing isn't available yet"},
		{"unknown type", "gcp", "gcp:unknown/type:Unknown", `unsupported resource type "gcp:unknown/type:Unknown"`},
		{"network", "gcp", "gcp:compute/network:Network", `unsupported resource type "gcp:compute/network:Network"`},
		{
			"subnetwork",
			"gcp",
			"gcp:compute/subnetwork:Subnetwork",
			`unsupported resource type "gcp:compute/subnetwork:Subnetwork"`,
		},
		{
			"paid firewall policy",
			"gcp",
			"gcp:compute/firewallPolicy:FirewallPolicy",
			`unsupported resource type "gcp:compute/firewallPolicy:FirewallPolicy"`,
		},
		{
			"paid Cloud NAT",
			"gcp",
			"gcp:compute/routerNat:RouterNat",
			`unsupported resource type "gcp:compute/routerNat:RouterNat"`,
		},
		{"empty type", "gcp", "", `unsupported resource type ""`},
		{"other provider", "aws", "compute/instance", `provider must be "gcp", got "aws"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := newTestPlugin(t).Supports(context.Background(), &pbc.SupportsRequest{
				Resource: descriptor(tt.provider, tt.resourceType),
			})
			require.NoError(t, err)
			assert.False(t, resp.GetSupported())
			assert.Contains(t, resp.GetReason(), tt.reason)
		})
	}
}

func TestGetProjectedCost_UnpriceableRequest_ReturnsError(t *testing.T) {
	withSKU := descriptor("gcp", "gcp:compute/instance:Instance")
	withSKU.Sku = "n1-standard-1"

	tests := []struct {
		name string
		req  *pbc.GetProjectedCostRequest
		code codes.Code
	}{
		{"nil request", nil, codes.InvalidArgument},
		{"nil resource", &pbc.GetProjectedCostRequest{}, codes.InvalidArgument},
		{"other provider", projectedRequest(descriptor("aws", "compute/instance")), codes.InvalidArgument},
		{"unknown type", projectedRequest(descriptor("gcp", "gcp:unknown/type:Unknown")), codes.InvalidArgument},
		{"network", projectedRequest(descriptor("gcp", "gcp:compute/network:Network")), codes.InvalidArgument},
		{
			"subnetwork", projectedRequest(descriptor("gcp", "gcp:compute/subnetwork:Subnetwork")),
			codes.InvalidArgument,
		},
		{
			"paid firewall policy",
			projectedRequest(descriptor("gcp", "gcp:compute/networkFirewallPolicy:NetworkFirewallPolicy")),
			codes.InvalidArgument,
		},
		{
			"paid Cloud NAT", projectedRequest(descriptor("gcp", "gcp:compute/routerNat:RouterNat")),
			codes.InvalidArgument,
		},
		{"compute without SKU", projectedRequest(descriptor("gcp", "compute/instance")), codes.InvalidArgument},
		{"compute with SKU", projectedRequest(withSKU), codes.FailedPrecondition},
		{"storage", projectedRequest(descriptor("gcp", "gcp:storage/bucket:Bucket")), codes.Unimplemented},
		{
			"sql", projectedRequest(descriptor("gcp", "gcp:sql/databaseInstance:DatabaseInstance")),
			codes.Unimplemented,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := newTestPlugin(t).GetProjectedCost(context.Background(), tt.req)
			assert.Equal(t, tt.code, status.Code(err))
			assert.Nil(t, resp)
		})
	}
}

func TestFreeResource_EveryEntry_IsSupportedAndExplicitlyFree(t *testing.T) {
	require.NotEmpty(t, pricing.FreeResources())
	p := newTestPlugin(t)

	for _, free := range pricing.FreeResources() {
		for _, resourceType := range []string{free.Canonical, free.PulumiType} {
			t.Run(resourceType, func(t *testing.T) {
				supports, err := p.Supports(context.Background(), &pbc.SupportsRequest{
					Resource: descriptor("gcp", resourceType),
				})
				require.NoError(t, err)
				assert.True(t, supports.GetSupported())

				resp, err := p.GetProjectedCost(
					context.Background(), projectedRequest(descriptor("gcp", resourceType)))
				require.NoError(t, err)
				require.NoError(t, pluginsdk.ValidateGetProjectedCostResponse(resp))
				assert.Zero(t, resp.GetUnitPrice())
				assert.Zero(t, resp.GetCostPerMonth())
				assert.Equal(t, "USD", resp.GetCurrency())
				assert.Equal(t,
					pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_STANDARD, resp.GetPricingCategory())
				assert.Contains(t, resp.GetBillingDetail(), "no direct charge for "+free.Canonical)
				assert.Contains(t, resp.GetBillingDetail(), free.BilledSeparately)
			})
		}
	}
}

func TestFreeResource_OtherProvider_IsRejected(t *testing.T) {
	free := sampleFreeResource(t)
	p := newTestPlugin(t)

	supports, err := p.Supports(context.Background(), &pbc.SupportsRequest{
		Resource: descriptor("aws", free.Canonical),
	})
	require.NoError(t, err)
	assert.False(t, supports.GetSupported())

	_, err = p.GetProjectedCost(context.Background(), projectedRequest(descriptor("aws", free.Canonical)))
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func projectedRequest(resource *pbc.ResourceDescriptor) *pbc.GetProjectedCostRequest {
	return &pbc.GetProjectedCostRequest{Resource: resource}
}
