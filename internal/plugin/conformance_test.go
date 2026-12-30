package plugin

import (
	"context"
	"testing"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	sdktesting "github.com/rshade/finfocus-spec/sdk/go/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestSDKConformance_FreeResource_PassesEveryLevel(t *testing.T) {
	requireConformance(t, descriptor("gcp", sampleFreeResource(t).PulumiType))
}

func TestSDKConformance_ComputeInstance_PassesEveryLevel(t *testing.T) {
	requireConformance(t, computeInstance("gcp:compute/instance:Instance", "us-central1", "n2-standard-4"))
}

func requireConformance(t *testing.T, sample *pbc.ResourceDescriptor) {
	t.Helper()
	served := pluginsdk.NewServerWithOptions(newTestPlugin(t), nil, nil, Info(Version))

	for _, level := range []sdktesting.ConformanceLevel{
		sdktesting.ConformanceLevelBasic,
		sdktesting.ConformanceLevelStandard,
		sdktesting.ConformanceLevelAdvanced,
	} {
		t.Run(level.String(), func(t *testing.T) {
			result, err := sdktesting.RunConformance(served, level,
				sdktesting.WithSampleResource(sample), sdktesting.WithExpectedName(Name))
			require.NoError(t, err)

			for _, category := range result.Categories {
				for _, check := range category.Results {
					assert.True(t, check.Success, "%s check on %s failed: %v %s",
						category.Name, check.Method, check.Error, check.Details)
				}
			}
			assert.Zero(t, result.Summary.Failed)
			assert.Positive(t, result.Summary.Passed)
		})
	}
}

func TestServedPluginInfo_AdvertisesProjectedCostsOnly(t *testing.T) {
	served := pluginsdk.NewServerWithOptions(newTestPlugin(t), nil, nil, Info(Version))

	info, err := served.GetPluginInfo(context.Background(), &pbc.GetPluginInfoRequest{})
	require.NoError(t, err)
	name, err := served.Name(context.Background(), &pbc.NameRequest{})
	require.NoError(t, err)

	assert.Equal(t, name.GetName(), info.GetName())
	assert.Equal(t,
		[]pbc.PluginCapability{pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS},
		info.GetCapabilities())
}

func TestUnservedRPCs_ReturnUnimplemented(t *testing.T) {
	p := newTestPlugin(t)

	_, actualErr := p.GetActualCost(context.Background(), &pbc.GetActualCostRequest{})
	_, specErr := p.GetPricingSpec(context.Background(), &pbc.GetPricingSpecRequest{})
	_, estimateErr := p.EstimateCost(context.Background(), &pbc.EstimateCostRequest{})
	for name, err := range map[string]error{
		"GetActualCost": actualErr, "GetPricingSpec": specErr, "EstimateCost": estimateErr,
	} {
		assert.Equal(t, codes.Unimplemented, status.Code(err), name)
	}
}
