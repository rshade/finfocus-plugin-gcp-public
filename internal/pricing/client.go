// Package pricing holds what the plugin knows about Google Cloud prices.
package pricing

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rs/zerolog"

	"github.com/rshade/finfocus-plugin-gcp-public/internal/catalog"
)

const maxPriceAge = 30 * 24 * time.Hour

// ErrNoPrice reports a machine type that the plugin will not price.
var ErrNoPrice = errors.New("no price")

// Client answers from the saved price lists, which it reads once. It never
// changes afterwards, so concurrent calls are safe.
type Client struct {
	rates      computeRates
	machines   map[string]machineType
	downloaded time.Time
}

// ComputePrice is the on-demand list price of a machine type in a region.
type ComputePrice struct {
	// Hourly is the USD price of one hour.
	Hourly float64
	// Detail shows how Hourly is made up.
	Detail string
	// Downloaded is when the price list was fetched.
	Downloaded time.Time
}

// Load reads the saved Compute Engine lists from dir.
func Load(dir string, logger zerolog.Logger) (*Client, error) {
	return loadAt(dir, logger, time.Now())
}

func loadAt(dir string, logger zerolog.Logger, now time.Time) (*Client, error) {
	skus, err := catalog.Read[sku](dir, catalog.ComputeSKUs)
	if err != nil {
		return nil, err
	}
	machines, err := catalog.Read[machineType](dir, catalog.MachineTypes)
	if err != nil {
		return nil, err
	}
	if now.Sub(skus.Downloaded) > maxPriceAge {
		logger.Warn().
			Time("downloaded", skus.Downloaded).
			Msg("the price list is more than 30 days old, download a new one with update-prices")
	}
	return &Client{
		rates:      indexRates(skus.Items),
		machines:   indexMachines(machines.Items),
		downloaded: skus.Downloaded,
	}, nil
}

// ComputePrice prices a machine type, or returns ErrNoPrice with the reason.
func (c *Client) ComputePrice(region, name string) (ComputePrice, error) {
	refuse := func(reason string) (ComputePrice, error) {
		return ComputePrice{}, fmt.Errorf("%w for %s in %s: %s", ErrNoPrice, name, region, reason)
	}

	machine, ok := c.machines[name]
	series, checked := checkedSeriesOf(name)
	switch {
	case !ok:
		return refuse("unknown machine type")
	case len(machine.Accelerators) > 0:
		return refuse("machine types with a GPU or TPU are not priced yet")
	case machine.BundledLocalSSDs != nil:
		return refuse("machine types with bundled local SSD are not priced yet")
	case !checked:
		return refuse("its price is not checked against Google's pricing page yet")
	case !machine.regions[region]:
		return refuse("not offered in the region")
	}

	if series.wholeInstance {
		hourly, found := c.rates.price(region, series.rate, kindInstance)
		if !found {
			return refuse("the price list has no single price for it")
		}
		return ComputePrice{
			Hourly: hourly, Detail: fmt.Sprintf("$%s/hour", trimZeros(hourly)), Downloaded: c.downloaded,
		}, nil
	}

	// A zero here would give a price that is too low, or zero.
	if machine.VCPUs <= 0 || machine.MemoryMiB <= 0 {
		return refuse("its entry has no vCPU count or memory size")
	}
	vcpuRate, vcpuFound := c.rates.price(region, series.rate, kindCore)
	memoryRate, memoryFound := c.rates.price(region, series.rate, kindRAM)
	if !vcpuFound || !memoryFound {
		return refuse("the price list has no single price for its vCPUs and memory")
	}
	vcpus, memory := series.billedVCPUs(machine), float64(machine.MemoryMiB)/mibPerGiB
	return ComputePrice{
		Hourly: vcpus*vcpuRate + memory*memoryRate,
		Detail: fmt.Sprintf("%s vCPU at $%s/hour and %s GiB at $%s/hour",
			trimZeros(vcpus), trimZeros(vcpuRate), trimZeros(memory), trimZeros(memoryRate)),
		Downloaded: c.downloaded,
	}, nil
}

// trimZeros prints a number with up to nine decimals, Google's precision.
func trimZeros(value float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.9f", value), "0"), ".")
}
