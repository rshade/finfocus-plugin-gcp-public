package pricing

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-plugin-gcp-public/internal/catalog"
)

const fixtureDir = "../catalog/testdata/finfocus-plugin-gcp-public"

func loadFixture(t *testing.T) *Client {
	t.Helper()
	client, err := Load(fixtureDir, zerolog.Nop())
	require.NoError(t, err)
	return client
}

// The prices up to g1-small were read on 2026-12-29 from
// https://cloud.google.com/products/compute/pricing/general-purpose, and the
// last from the memory-optimized page beside it.
func TestComputePrice_KnownMachineTypes_MatchGooglePage(t *testing.T) {
	tests := []struct {
		machineType, region string
		hourly              float64
	}{
		{"n2-standard-4", "us-central1", 0.194236},
		{"n1-standard-1", "us-central1", 0.04749975},
		{"e2-micro", "us-central1", 0.008376428},
		{"e2-small", "us-central1", 0.016752855},
		{"e2-medium", "us-central1", 0.03350571},
		{"f1-micro", "us-central1", 0.0076},
		{"g1-small", "us-central1", 0.0257},
		{"m4-ultramem-224", "us-west1", 41.46412584},
	}
	for _, tt := range tests {
		t.Run(tt.machineType, func(t *testing.T) {
			price, err := loadFixture(t).ComputePrice(tt.region, tt.machineType)
			require.NoError(t, err)
			assert.InDelta(t, tt.hourly, price.Hourly, 1e-6)
			assert.Equal(t, "2026-12-29", price.Downloaded.Format(time.DateOnly))
		})
	}
}

func TestComputePrice_UncheckedOrAmbiguous_IsRefused(t *testing.T) {
	tests := []struct {
		name, machineType, region, reason string
	}{
		{"old name of a memory-optimized type", "n1-megamem-96", "us-central1", "not checked"},
		{"unchecked series", "c4n-standard-2", "us-central1", "not checked"},
		{"attached GPU", "a2-highgpu-1g", "us-central1", "GPU"},
		{"bundled local SSD", "c3-standard-4-lssd", "us-central1", "local SSD"},
		{"two prices for one rate", "m1-megamem-96", "asia-northeast1", "no single price"},
		{"not offered in the region", "n2-standard-4", "europe-west1", "not offered"},
		{"unknown name", "made-up-4", "us-central1", "unknown machine type"},
		{"custom type", "n2-custom-4-8192", "us-central1", "unknown machine type"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			price, err := loadFixture(t).ComputePrice(tt.region, tt.machineType)
			require.ErrorIs(t, err, ErrNoPrice)
			require.ErrorContains(t, err, tt.reason)
			assert.ErrorContains(t, err, tt.machineType)
			assert.Zero(t, price)
		})
	}
}

func TestCheckedSeriesOf_OnlyComparedNames_AreAccepted(t *testing.T) {
	for name, rate := range map[string]string{
		"n2-standard-4":          "N2 Instance",
		"c4d-highcpu-384-metal":  "C4D Instance",
		"m4-ultramem-112":        "M4 Instance",
		"m4-ultramem-224":        "M4Ultramem224 Instance",
		"e2-small":               "E2 Instance",
		"h4d-megamem-192":        "",
		"h4d-megamem-192-lssd":   "",
		"m4-hypermem-16":         "",
		"n1-megamem-96":          "",
		"n1-ultramem-40":         "",
		"n2-newfamily-4":         "",
		"n2-standard-4-newkind":  "",
		"n2-standard-4-metal":    "",
		"n2-standard":            "",
		"n2":                     "",
		"e2-standard-2-e2-small": "",
	} {
		found, checked := checkedSeriesOf(name)
		assert.Equal(t, rate != "", checked, name)
		assert.Equal(t, rate, found.rate, name)
	}
}

func TestComputePrice_MissingMachineSize_IsRefused(t *testing.T) {
	for _, field := range []string{"guestCpus", "memoryMb"} {
		client := editFixture(t, catalog.MachineTypes, "name", "n2-standard-4", func(item map[string]any) {
			delete(item, field)
		})
		_, err := client.ComputePrice("us-central1", "n2-standard-4")
		require.ErrorIs(t, err, ErrNoPrice, field)
		assert.ErrorContains(t, err, "no vCPU count or memory size")
	}
}

func TestIndexRates_ConflictInOneRegion_KeepsTheOthers(t *testing.T) {
	list, err := catalog.Read[sku](fixtureDir, catalog.ComputeSKUs)
	require.NoError(t, err)
	index := slices.IndexFunc(list.Items, func(item sku) bool {
		return item.Description == "N2 Instance Core running in Americas"
	})
	require.GreaterOrEqual(t, index, 0)
	first, second := list.Items[index], list.Items[index]
	first.ServiceRegions = []string{"us-central1"}
	first.PricingInfo = slices.Clone(first.PricingInfo)
	first.PricingInfo[0].PricingExpression.TieredRates = slices.Clone(
		first.PricingInfo[0].PricingExpression.TieredRates,
	)
	first.PricingInfo[0].PricingExpression.TieredRates[0].UnitPrice.Nanos++
	second.ServiceRegions = []string{"us-central1", "us-east1"}

	rates := indexRates([]sku{first, second})
	_, found := rates.price("us-central1", "N2 Instance", kindCore)
	assert.False(t, found)
	_, found = rates.price("us-east1", "N2 Instance", kindCore)
	assert.True(t, found)
}

func editRates(t *testing.T, description string, edit func(tieredRates []any) []any) *Client {
	t.Helper()
	return editSKU(t, description, func(item map[string]any) {
		info := item["pricingInfo"].([]any)[0].(map[string]any)["pricingExpression"].(map[string]any)
		info["tieredRates"] = edit(info["tieredRates"].([]any))
	})
}

func editSKU(t *testing.T, description string, edit func(item map[string]any)) *Client {
	t.Helper()
	return editFixture(t, catalog.ComputeSKUs, "description", description, edit)
}

// editFixture copies the fixtures and changes the entries of one list whose
// field has this value.
func editFixture(t *testing.T, file, field, value string, edit func(item map[string]any)) *Client {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.CopyFS(dir, os.DirFS(fixtureDir)))
	list, err := catalog.Read[map[string]any](fixtureDir, file)
	require.NoError(t, err)
	edited := false
	for _, item := range list.Items {
		if item[field] == value {
			edit(item)
			edited = true
		}
	}
	require.True(t, edited)
	data, err := json.Marshal(list)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, file), data, 0o600))
	client, err := Load(dir, zerolog.Nop())
	require.NoError(t, err)
	return client
}

func TestComputePrice_UnusableRate_IsRefused(t *testing.T) {
	for name, edit := range map[string]func([]any) []any{
		"missing": func([]any) []any { return nil },
		"tiered":  func(rates []any) []any { return append(rates, rates[0]) },
		"zero": func(rates []any) []any {
			rates[0].(map[string]any)["unitPrice"] = map[string]any{"currencyCode": "USD", "units": "0", "nanos": 0}
			return rates
		},
		"other currency": func(rates []any) []any {
			rates[0].(map[string]any)["unitPrice"].(map[string]any)["currencyCode"] = "EUR"
			return rates
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := editRates(t, "N2 Instance Ram running in Americas", edit)
			_, err := client.ComputePrice("us-central1", "n2-standard-4")
			require.ErrorIs(t, err, ErrNoPrice)
			assert.ErrorContains(t, err, "no single price")
		})
	}
}

func TestComputePrice_SeveralPriceVersions_IsRefused(t *testing.T) {
	client := editSKU(t, "N2 Instance Core running in Americas", func(item map[string]any) {
		info := item["pricingInfo"].([]any)
		item["pricingInfo"] = append(info, info[0])
	})
	_, err := client.ComputePrice("us-central1", "n2-standard-4")
	assert.ErrorIs(t, err, ErrNoPrice)
}

func TestComputePrice_OtherUsageTypes_AreIgnored(t *testing.T) {
	for _, usageType := range []string{"Preemptible", "Commit1Yr"} {
		client := editSKU(t, "N2 Instance Core running in Americas", func(item map[string]any) {
			item["category"].(map[string]any)["usageType"] = usageType
		})
		_, err := client.ComputePrice("us-central1", "n2-standard-4")
		assert.ErrorIs(t, err, ErrNoPrice, usageType)
	}
}

func TestComputePrice_WholeUnits_AreAdded(t *testing.T) {
	client := editRates(t, "N2 Instance Core running in Americas", func(rates []any) []any {
		rates[0].(map[string]any)["unitPrice"].(map[string]any)["units"] = "2"
		return rates
	})
	price, err := client.ComputePrice("us-central1", "n2-standard-4")
	require.NoError(t, err)
	assert.InDelta(t, 0.194236+8, price.Hourly, 1e-6)
}

func TestLoad_OldPriceList_Warns(t *testing.T) {
	downloaded := time.Date(2026, 12, 29, 12, 34, 0, 0, time.UTC)
	for _, tt := range []struct {
		age   time.Duration
		warns int
	}{{29 * 24 * time.Hour, 0}, {31 * 24 * time.Hour, 1}} {
		var logs bytes.Buffer
		client, err := loadAt(fixtureDir, zerolog.New(&logs), downloaded.Add(tt.age))
		require.NoError(t, err)
		assert.Equal(t, tt.warns, strings.Count(logs.String(), "update-prices"))
		_, err = client.ComputePrice("us-central1", "n2-standard-4")
		assert.NoError(t, err)
	}
}

func TestLoad_NoFiles_ReturnsNotDownloaded(t *testing.T) {
	_, err := Load(t.TempDir(), zerolog.Nop())
	assert.ErrorIs(t, err, catalog.ErrNotDownloaded)
}
