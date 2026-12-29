package pricing

import (
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	client, err := NewClient(logger)
	require.NoError(t, err)
	require.NotNil(t, client)
}

func TestGetComputeEnginePrice_NotYetImplemented(t *testing.T) {
	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	client, err := NewClient(logger)
	require.NoError(t, err)

	price, found := client.GetComputeEnginePrice("us-central1", "n1-standard-1")
	require.False(t, found)
	require.Equal(t, 0.0, price)
}
