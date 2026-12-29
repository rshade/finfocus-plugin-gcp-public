package pricing

import "slices"

// FreeResource is a GCP resource type that Google's pricing pages say carries
// no charge of its own.
type FreeResource struct {
	// Canonical is the short type name, such as compute/firewall.
	Canonical string
	// PulumiType is the type token that FinFocus core sends.
	PulumiType string
	// Source is the Google page that says the type is free.
	Source string
	// SourceRead is the date Source was last read, as YYYY-MM-DD.
	SourceRead string
	// BilledSeparately names the settings and attached resources that do cost money.
	BilledSeparately string
}

// freeResources holds a type only when its Source says outright that it is
// free. A page that merely lists no price for the type is not enough.
var freeResources = []FreeResource{
	{
		Canonical:        "compute/firewall",
		PulumiType:       "gcp:compute/firewall:Firewall",
		Source:           "https://cloud.google.com/firewall/pricing",
		SourceRead:       "2026-12-28",
		BilledSeparately: "Firewall Rules Logging and Cloud NGFW firewall policies",
	},
	{
		Canonical:  "compute/router",
		PulumiType: "gcp:compute/router:Router",
		Source:     "https://cloud.google.com/vpc/network-pricing",
		SourceRead: "2026-12-28",
		BilledSeparately: "control plane (BGP) traffic at general networking rates, " +
			"negligible in most cases, and Cloud NAT",
	},
}

// FreeResources returns every known free resource type.
func FreeResources() []FreeResource {
	return slices.Clone(freeResources)
}

// LookupFree finds a free resource by its exact canonical type or Pulumi token.
func LookupFree(resourceType string) (FreeResource, bool) {
	for _, free := range freeResources {
		if resourceType == free.Canonical || resourceType == free.PulumiType {
			return free, true
		}
	}
	return FreeResource{}, false
}
