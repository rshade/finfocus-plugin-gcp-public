package pricing

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFreeResources_EveryEntry_IsDocumentedAndUnique(t *testing.T) {
	require.NotEmpty(t, FreeResources())
	seen := map[string]bool{}
	for _, free := range FreeResources() {
		assert.Regexp(t, `^[a-z]+/[a-zA-Z]+$`, free.Canonical)
		assert.True(t, strings.HasPrefix(free.PulumiType, "gcp:"+free.Canonical+":"), free.PulumiType)
		assert.Regexp(t, `^https://(docs\.)?cloud\.google\.com/`, free.Source)
		_, err := time.Parse(time.DateOnly, free.SourceRead)
		require.NoError(t, err, "%s: SourceRead must be a date", free.Canonical)
		assert.NotEmpty(t, free.BilledSeparately, free.Canonical)

		assert.False(t, seen[free.Canonical], "duplicate %s", free.Canonical)
		seen[free.Canonical] = true
	}
}

func TestLookupFree_MatchesExactTypesOnly(t *testing.T) {
	tests := []struct {
		resourceType string
		want         string
	}{
		{"compute/firewall", "compute/firewall"},
		{"gcp:compute/firewall:Firewall", "compute/firewall"},
		{"compute/router", "compute/router"},
		{"gcp:compute/router:Router", "compute/router"},

		{"gcp:compute/firewallPolicy:FirewallPolicy", ""},
		{"gcp:compute/firewallPolicyRule:FirewallPolicyRule", ""},
		{"gcp:compute/networkFirewallPolicy:NetworkFirewallPolicy", ""},
		{"compute/firewallPolicy", ""},
		{"gcp:compute/routerNat:RouterNat", ""},
		{"compute/routerNat", ""},
		{"gcp:compute/network:Network", ""},
		{"compute/network", ""},
		{"gcp:compute/subnetwork:Subnetwork", ""},
		{"compute/subnetwork", ""},
		{"gcp:compute/instance:Instance", ""},
		{"gcp:compute/firewall:firewall", ""},
		{"COMPUTE/FIREWALL", ""},
		{" compute/firewall", ""},
		{"firewall", ""},
		{"compute/firewal", ""},
		{"compute/firewalls", ""},
		{"gcp:compute/firewall:Firewal", ""},
		{"gcp:compute/firewall", ""},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.resourceType, func(t *testing.T) {
			got, ok := LookupFree(tt.resourceType)
			assert.Equal(t, tt.want != "", ok)
			assert.Equal(t, tt.want, got.Canonical)
		})
	}
}

// A type is free only after someone has read Google's page for it. This list is
// that review: extend it together with the table, never to make the test pass.
func TestFreeResources_MatchReviewedSources(t *testing.T) {
	reviewed := map[string]string{
		"compute/firewall": "https://cloud.google.com/firewall/pricing",
		"compute/router":   "https://cloud.google.com/vpc/network-pricing",
	}
	got := map[string]string{}
	for _, free := range FreeResources() {
		got[free.Canonical] = free.Source
	}
	assert.Equal(t, reviewed, got)
}
