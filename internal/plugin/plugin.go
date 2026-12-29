package plugin

import (
	"context"

	"github.com/rs/zerolog"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/rshade/finfocus-plugin-gcp-public/internal/pricing"
)

const (
	hoursPerMonth = 730
	currencyUSD   = "USD"
)

type GCPPublicPlugin struct {
	version       string
	pricingClient *pricing.Client
	logger        zerolog.Logger
}

func NewGCPPublicPlugin(version string, pricingClient *pricing.Client, logger zerolog.Logger) *GCPPublicPlugin {
	return &GCPPublicPlugin{
		version:       version,
		pricingClient: pricingClient,
		logger:        logger,
	}
}

func (p *GCPPublicPlugin) Name() string {
	return "gcp-public"
}

func (p *GCPPublicPlugin) Supports(ctx context.Context, req *pbc.SupportsRequest) (*pbc.SupportsResponse, error) {
	_ = ctx
	if req == nil || req.GetResource() == nil {
		return nil, status.Error(codes.InvalidArgument, "resource descriptor is required")
	}

	if req.GetResource().GetProvider() != "gcp" {
		return &pbc.SupportsResponse{
			Supported: false,
			Reason:    "provider must be 'gcp'",
		}, nil
	}

	supported := p.isSupportedResourceType(req.GetResource().GetResourceType())
	if !supported {
		return &pbc.SupportsResponse{
			Supported: false,
			Reason:    "resource type not yet supported by gcp-public plugin",
		}, nil
	}

	return &pbc.SupportsResponse{
		Supported: true,
	}, nil
}

func (p *GCPPublicPlugin) isSupportedResourceType(resourceType string) bool {
	switch resourceType {
	case "compute/instance", "gcp:compute/instance:Instance":
		return true
	case "storage/bucket", "gcp:storage/bucket:Bucket":
		return true
	case "sql/databaseInstance", "gcp:sql/databaseInstance:DatabaseInstance":
		return true
	default:
		return false
	}
}

func (p *GCPPublicPlugin) GetProjectedCost(
	ctx context.Context,
	req *pbc.GetProjectedCostRequest,
) (*pbc.GetProjectedCostResponse, error) {
	_ = ctx
	if req == nil || req.GetResource() == nil {
		return nil, status.Error(codes.InvalidArgument, "resource descriptor is required")
	}

	resource := req.GetResource()

	if resource.GetProvider() != "gcp" {
		return nil, status.Error(codes.InvalidArgument, "provider must be 'gcp'")
	}

	switch resource.GetResourceType() {
	case "compute/instance", "gcp:compute/instance:Instance":
		return p.estimateComputeInstance(resource)
	case "storage/bucket", "gcp:storage/bucket:Bucket":
		return nil, status.Error(codes.Unimplemented, "Cloud Storage estimation not yet implemented (task P2.2)")
	case "sql/databaseInstance", "gcp:sql/databaseInstance:DatabaseInstance":
		return nil, status.Error(codes.Unimplemented, "Cloud SQL estimation not yet implemented (task P2.3)")
	default:
		return nil, status.Error(codes.InvalidArgument, "unsupported resource type")
	}
}

func (p *GCPPublicPlugin) estimateComputeInstance(
	resource *pbc.ResourceDescriptor,
) (*pbc.GetProjectedCostResponse, error) {
	if resource.GetSku() == "" {
		return nil, status.Error(codes.InvalidArgument, "SKU (machine type) is required for Compute Engine estimation")
	}

	hourlyRate, found := p.pricingClient.GetComputeEnginePrice(resource.GetRegion(), resource.GetSku())
	if !found {
		return nil, status.Error(codes.FailedPrecondition, "pricing data not available for machine type in region")
	}

	monthlyRate := hourlyRate * hoursPerMonth
	return &pbc.GetProjectedCostResponse{
		UnitPrice:     hourlyRate,
		Currency:      currencyUSD,
		CostPerMonth:  monthlyRate,
		BillingDetail: "On-demand Linux, 730 hrs/month (compute only)",
	}, nil
}

func (p *GCPPublicPlugin) GetActualCost(
	_ context.Context,
	_ *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetActualCost not yet implemented (task P2)")
}

func (p *GCPPublicPlugin) GetPricingSpec(
	_ context.Context,
	_ *pbc.GetPricingSpecRequest,
) (*pbc.GetPricingSpecResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetPricingSpec not yet implemented (task P2)")
}

func (p *GCPPublicPlugin) EstimateCost(
	_ context.Context,
	_ *pbc.EstimateCostRequest,
) (*pbc.EstimateCostResponse, error) {
	return nil, status.Error(codes.Unimplemented, "EstimateCost not yet implemented (task P2)")
}
