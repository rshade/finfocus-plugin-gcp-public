// Package plugin implements the FinFocus cost source service for Google Cloud.
package plugin

import (
	"context"
	"fmt"
	"time"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/rshade/finfocus-plugin-gcp-public/internal/pricing"
)

const (
	hoursPerMonth = 730
	currencyUSD   = "USD"

	typeComputeInstance   = "compute/instance"
	pulumiComputeInstance = "gcp:compute/instance:Instance"

	serviceStorage = "Cloud Storage"
	serviceSQL     = "Cloud SQL"
)

// GCPPublicPlugin implements pluginsdk.Plugin for Google Cloud resources.
type GCPPublicPlugin struct {
	pricingClient *pricing.Client
}

// NewGCPPublicPlugin returns a plugin that reads prices from pricingClient.
func NewGCPPublicPlugin(pricingClient *pricing.Client) *GCPPublicPlugin {
	return &GCPPublicPlugin{pricingClient: pricingClient}
}

// Name returns the plugin's registry name.
func (p *GCPPublicPlugin) Name() string {
	return Name
}

// Supports reports whether the plugin can price a resource, and why not when it can't.
func (p *GCPPublicPlugin) Supports(_ context.Context, req *pbc.SupportsRequest) (*pbc.SupportsResponse, error) {
	resource := req.GetResource()
	if resource == nil {
		return nil, status.Error(codes.InvalidArgument, "resource descriptor is required")
	}

	if resource.GetProvider() != providerGCP {
		return &pbc.SupportsResponse{Supported: false, Reason: providerReason(resource.GetProvider())}, nil
	}

	if _, free := pricing.LookupFree(resource.GetResourceType()); free {
		return &pbc.SupportsResponse{Supported: true}, nil
	}

	if isComputeInstance(resource.GetResourceType()) {
		if _, err := p.computePrice(resource); err != nil {
			return &pbc.SupportsResponse{Supported: false, Reason: status.Convert(err).Message()}, nil
		}
		return &pbc.SupportsResponse{Supported: true}, nil
	}

	reason := unsupportedReason(resource.GetResourceType())
	if service, known := unpricedService(resource.GetResourceType()); known {
		reason = unpricedReason(service)
	}
	return &pbc.SupportsResponse{Supported: false, Reason: reason}, nil
}

func isComputeInstance(resourceType string) bool {
	return resourceType == typeComputeInstance || resourceType == pulumiComputeInstance
}

// unpricedService names the Google Cloud service behind a known resource type
// that has no price yet.
func unpricedService(resourceType string) (string, bool) {
	switch resourceType {
	case "storage/bucket", "gcp:storage/bucket:Bucket":
		return serviceStorage, true
	case "sql/databaseInstance", "gcp:sql/databaseInstance:DatabaseInstance":
		return serviceSQL, true
	default:
		return "", false
	}
}

func providerReason(provider string) string {
	return fmt.Sprintf("provider must be %q, got %q", providerGCP, provider)
}

func unsupportedReason(resourceType string) string {
	return fmt.Sprintf("unsupported resource type %q", resourceType)
}

func unpricedReason(service string) string {
	return service + " pricing isn't available yet"
}

// GetProjectedCost returns a monthly cost, or an error when no price is known.
// It never answers zero for a missing price, because core reads zero as free.
func (p *GCPPublicPlugin) GetProjectedCost(
	_ context.Context,
	req *pbc.GetProjectedCostRequest,
) (*pbc.GetProjectedCostResponse, error) {
	resource := req.GetResource()
	if resource == nil {
		return nil, status.Error(codes.InvalidArgument, "resource descriptor is required")
	}

	if resource.GetProvider() != providerGCP {
		return nil, status.Error(codes.InvalidArgument, providerReason(resource.GetProvider()))
	}

	if free, ok := pricing.LookupFree(resource.GetResourceType()); ok {
		return freeResponse(free), nil
	}

	if isComputeInstance(resource.GetResourceType()) {
		return p.estimateComputeInstance(resource)
	}

	service, known := unpricedService(resource.GetResourceType())
	if !known {
		return nil, status.Error(codes.InvalidArgument, unsupportedReason(resource.GetResourceType()))
	}
	return nil, status.Error(codes.Unimplemented, unpricedReason(service))
}

// freeResponse states in billing_detail that the zero is a real price. The
// spec has no zero-cost field on this response.
func freeResponse(free pricing.FreeResource) *pbc.GetProjectedCostResponse {
	detail := fmt.Sprintf("no direct charge for %s (%s, read %s); billed separately: %s",
		free.Canonical, free.Source, free.SourceRead, free.BilledSeparately)
	return pluginsdk.NewGetProjectedCostResponse(
		pluginsdk.WithProjectedCostDetails(0, currencyUSD, 0, detail),
		pluginsdk.WithProjectedCostPricingCategory(pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_STANDARD),
	)
}

func (p *GCPPublicPlugin) estimateComputeInstance(
	resource *pbc.ResourceDescriptor,
) (*pbc.GetProjectedCostResponse, error) {
	price, err := p.computePrice(resource)
	if err != nil {
		return nil, err
	}
	detail := fmt.Sprintf(
		"on-demand list price for %s in %s, downloaded %s: %s, %d hours a month; "+
			"excludes disks, attached GPUs, licenses, network traffic, and discounts",
		resource.GetSku(), resource.GetRegion(), price.Downloaded.Format(time.DateOnly), price.Detail, hoursPerMonth)
	return pluginsdk.NewGetProjectedCostResponse(
		pluginsdk.WithProjectedCostDetails(price.Hourly, currencyUSD, price.Hourly*hoursPerMonth, detail),
		pluginsdk.WithProjectedCostPricingCategory(pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_STANDARD),
	), nil
}

// computePrice returns a gRPC status error, so Supports and GetProjectedCost
// give the same reason.
func (p *GCPPublicPlugin) computePrice(resource *pbc.ResourceDescriptor) (pricing.ComputePrice, error) {
	if resource.GetSku() == "" {
		return pricing.ComputePrice{}, status.Error(codes.InvalidArgument,
			"a machine type (SKU) is required for Compute Engine")
	}
	if resource.GetRegion() == "" {
		return pricing.ComputePrice{}, status.Error(codes.InvalidArgument, "a region is required for Compute Engine")
	}
	price, err := p.pricingClient.ComputePrice(resource.GetRegion(), resource.GetSku())
	if err != nil {
		return pricing.ComputePrice{}, status.Error(codes.NotFound, err.Error())
	}
	return price, nil
}

// GetActualCost is required by pluginsdk.Plugin and always returns Unimplemented.
func (p *GCPPublicPlugin) GetActualCost(
	_ context.Context,
	_ *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetActualCost not implemented")
}

// GetPricingSpec is required by pluginsdk.Plugin and always returns Unimplemented.
func (p *GCPPublicPlugin) GetPricingSpec(
	_ context.Context,
	_ *pbc.GetPricingSpecRequest,
) (*pbc.GetPricingSpecResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetPricingSpec not implemented")
}

// EstimateCost is required by pluginsdk.Plugin and always returns Unimplemented.
func (p *GCPPublicPlugin) EstimateCost(
	_ context.Context,
	_ *pbc.EstimateCostRequest,
) (*pbc.EstimateCostResponse, error) {
	return nil, status.Error(codes.Unimplemented, "EstimateCost not implemented")
}
