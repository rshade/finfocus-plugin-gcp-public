package plugin

import (
	"context"
	"testing"

	"github.com/rs/zerolog"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/rshade/finfocus-plugin-gcp-public/internal/pricing"
)

func TestName(t *testing.T) {
	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	client, err := pricing.NewClient(logger)
	require.NoError(t, err)
	plugin := NewGCPPublicPlugin("0.1.0-dev", client, logger)

	name := plugin.Name()
	assert.Equal(t, "gcp-public", name)
}

func TestSupports_InvalidRequest(t *testing.T) {
	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	client, err := pricing.NewClient(logger)
	require.NoError(t, err)
	plugin := NewGCPPublicPlugin("0.1.0-dev", client, logger)

	_, err = plugin.Supports(context.Background(), nil)
	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestSupports_GCPProvider(t *testing.T) {
	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	client, err := pricing.NewClient(logger)
	require.NoError(t, err)
	plugin := NewGCPPublicPlugin("0.1.0-dev", client, logger)

	tests := []struct {
		name         string
		resourceType string
		supported    bool
	}{
		{"Compute Instance", "gcp:compute/instance:Instance", true},
		{"Storage Bucket", "gcp:storage/bucket:Bucket", true},
		{"Cloud SQL", "gcp:sql/databaseInstance:DatabaseInstance", true},
		{"Unknown Type", "gcp:unknown/type:Unknown", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := plugin.Supports(context.Background(), &pbc.SupportsRequest{
				Resource: &pbc.ResourceDescriptor{
					Provider:     "gcp",
					ResourceType: tt.resourceType,
					Region:       "us-central1",
				},
			})
			require.NoError(t, err)
			assert.Equal(t, tt.supported, resp.GetSupported())
		})
	}
}

func TestSupports_NonGCPProvider(t *testing.T) {
	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	client, err := pricing.NewClient(logger)
	require.NoError(t, err)
	plugin := NewGCPPublicPlugin("0.1.0-dev", client, logger)

	resp, err := plugin.Supports(context.Background(), &pbc.SupportsRequest{
		Resource: &pbc.ResourceDescriptor{
			Provider:     "aws",
			ResourceType: "ec2",
			Region:       "us-east-1",
		},
	})
	require.NoError(t, err)
	assert.False(t, resp.GetSupported())
	assert.Contains(t, resp.GetReason(), "gcp")
}

func TestGetProjectedCost_InvalidRequest(t *testing.T) {
	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	client, err := pricing.NewClient(logger)
	require.NoError(t, err)
	plugin := NewGCPPublicPlugin("0.1.0-dev", client, logger)

	_, err = plugin.GetProjectedCost(context.Background(), nil)
	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestGetProjectedCost_CloudStorage_Unimplemented(t *testing.T) {
	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	client, err := pricing.NewClient(logger)
	require.NoError(t, err)
	plugin := NewGCPPublicPlugin("0.1.0-dev", client, logger)

	_, err = plugin.GetProjectedCost(context.Background(), &pbc.GetProjectedCostRequest{
		Resource: &pbc.ResourceDescriptor{
			Provider:     "gcp",
			ResourceType: "gcp:storage/bucket:Bucket",
			Region:       "us-central1",
		},
	})
	require.Error(t, err)
	assert.Equal(t, codes.Unimplemented, status.Code(err))
	assert.Contains(t, err.Error(), "P2.2")
}

func TestGetProjectedCost_MissingSKU(t *testing.T) {
	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	client, err := pricing.NewClient(logger)
	require.NoError(t, err)
	plugin := NewGCPPublicPlugin("0.1.0-dev", client, logger)

	_, err = plugin.GetProjectedCost(context.Background(), &pbc.GetProjectedCostRequest{
		Resource: &pbc.ResourceDescriptor{
			Provider:     "gcp",
			ResourceType: "gcp:compute/instance:Instance",
			Region:       "us-central1",
			Sku:          "",
		},
	})
	require.Error(t, err)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestGetProjectedCost_PricingNotFound(t *testing.T) {
	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	client, err := pricing.NewClient(logger)
	require.NoError(t, err)
	plugin := NewGCPPublicPlugin("0.1.0-dev", client, logger)

	_, err = plugin.GetProjectedCost(context.Background(), &pbc.GetProjectedCostRequest{
		Resource: &pbc.ResourceDescriptor{
			Provider:     "gcp",
			ResourceType: "gcp:compute/instance:Instance",
			Region:       "us-central1",
			Sku:          "n1-standard-1",
		},
	})
	require.Error(t, err)
	assert.Equal(t, codes.FailedPrecondition, status.Code(err))
}

func TestGetActualCost_Unimplemented(t *testing.T) {
	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	client, err := pricing.NewClient(logger)
	require.NoError(t, err)
	plugin := NewGCPPublicPlugin("0.1.0-dev", client, logger)

	_, err = plugin.GetActualCost(context.Background(), &pbc.GetActualCostRequest{})
	require.Error(t, err)
	assert.Equal(t, codes.Unimplemented, status.Code(err))
}
