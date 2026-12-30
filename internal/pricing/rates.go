package pricing

import (
	"strconv"
	"strings"
)

const (
	usageOnDemand = "OnDemand"

	nanosPerUnit = 1e9
	// gbPerGiB converts a price per GB, which some SKUs quote, to one per GiB.
	gbPerGiB = 1.073741824
)

type rateKind string

const (
	kindCore     rateKind = "Core"
	kindRAM      rateKind = "Ram"
	kindInstance rateKind = "Instance"
)

// sku is the part of a Billing Catalog SKU that sets a Compute Engine price.
type sku struct {
	Description string `json:"description"`
	Category    struct {
		UsageType string `json:"usageType"`
	} `json:"category"`
	ServiceRegions []string `json:"serviceRegions"`
	PricingInfo    []struct {
		PricingExpression struct {
			UsageUnit   string `json:"usageUnit"`
			TieredRates []struct {
				UnitPrice struct {
					CurrencyCode string `json:"currencyCode"`
					Units        string `json:"units"`
					Nanos        int64  `json:"nanos"`
				} `json:"unitPrice"`
			} `json:"tieredRates"`
		} `json:"pricingExpression"`
	} `json:"pricingInfo"`
}

type rateKey struct {
	region string
	name   string
	kind   rateKind
}

// computeRates holds hourly USD prices. An unusable or contradictory price is
// kept as zero, so a later duplicate cannot replace it.
type computeRates map[rateKey]float64

func (r computeRates) price(region, name string, kind rateKind) (float64, bool) {
	price := r[rateKey{region, name, kind}]
	return price, price > 0
}

func indexRates(skus []sku) computeRates {
	wanted := map[string]rateKey{}
	for _, series := range checkedSeries {
		if series.wholeInstance {
			wanted[series.rate] = rateKey{name: series.rate, kind: kindInstance}
			continue
		}
		for _, kind := range []rateKind{kindCore, kindRAM} {
			wanted[series.rate+" "+string(kind)] = rateKey{name: series.rate, kind: kind}
		}
	}

	rates := computeRates{}
	for _, item := range skus {
		if item.Category.UsageType != usageOnDemand {
			continue
		}
		// The place in "N2 Instance Core running in Americas" is only a label.
		// serviceRegions says where the price applies.
		label, _, _ := strings.Cut(item.Description, " running in ")
		key, ok := wanted[label]
		if !ok {
			continue
		}
		listed := hourlyPrice(item, key.kind)
		for _, region := range item.ServiceRegions {
			key.region = region
			price := listed
			if earlier, seen := rates[key]; seen && earlier != price {
				price = 0
			}
			rates[key] = price
		}
	}
	return rates
}

// hourlyPrice returns the USD price of a vCPU, a GiB, or an instance for one
// hour, and zero when the SKU has no single price of that kind.
func hourlyPrice(item sku, kind rateKind) float64 {
	if len(item.PricingInfo) != 1 {
		return 0
	}
	expression := item.PricingInfo[0].PricingExpression
	if len(expression.TieredRates) != 1 || expression.TieredRates[0].UnitPrice.CurrencyCode != "USD" {
		return 0
	}
	unitPrice := expression.TieredRates[0].UnitPrice
	units, err := strconv.ParseInt(unitPrice.Units, 10, 64)
	if err != nil {
		return 0
	}
	price := float64(units) + float64(unitPrice.Nanos)/nanosPerUnit

	switch {
	case kind == kindRAM && expression.UsageUnit == "GiBy.h":
		return price
	case kind == kindRAM && expression.UsageUnit == "GBy.h":
		return price * gbPerGiB
	case kind != kindRAM && expression.UsageUnit == "h":
		return price
	default:
		return 0
	}
}
