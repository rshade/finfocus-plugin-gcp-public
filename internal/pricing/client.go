package pricing

import (
	"github.com/rs/zerolog"
)

type Client struct {
	logger zerolog.Logger
}

func NewClient(logger zerolog.Logger) (*Client, error) {
	logger.Info().Msg("initializing GCP pricing client")

	client := &Client{
		logger: logger,
	}

	client.fetchPricingData()

	logger.Info().Msg("GCP pricing client initialized successfully")
	return client, nil
}

func (c *Client) fetchPricingData() {
	c.logger.Info().Msg("pricing data not implemented (task P1.1: Fetch pricing from Google Cloud Billing Catalog API)")
}

func (c *Client) GetComputeEnginePrice(region string, machineType string) (float64, bool) {
	c.logger.Debug().
		Str("region", region).
		Str("machine_type", machineType).
		Msg("pricing lookup not implemented (task P1.3: Lookup Compute Engine price in catalog)")
	return 0, false
}
