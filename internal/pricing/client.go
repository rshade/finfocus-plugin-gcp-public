// Package pricing holds what the plugin knows about Google Cloud prices.
package pricing

import (
	"github.com/rs/zerolog"
)

// Client looks up Google Cloud list prices. It has no data source yet.
type Client struct {
	logger zerolog.Logger
}

// NewClient returns a Client that logs to logger.
func NewClient(logger zerolog.Logger) (*Client, error) {
	logger.Info().Msg("no pricing data source yet: only free resource types are priced")
	return &Client{logger: logger}, nil
}

// GetComputeEnginePrice returns the hourly USD price of a machine type in a
// region, and false when the price is unknown.
func (c *Client) GetComputeEnginePrice(region string, machineType string) (float64, bool) {
	c.logger.Debug().
		Str("region", region).
		Str("machine_type", machineType).
		Msg("no Compute Engine price: pricing data source not implemented")
	return 0, false
}
