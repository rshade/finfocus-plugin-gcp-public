package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/rs/zerolog"
	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"

	"github.com/rshade/finfocus-plugin-gcp-public/internal/plugin"
	"github.com/rshade/finfocus-plugin-gcp-public/internal/pricing"
)

// version is overridden by GoReleaser through -X main.version.
var version = plugin.Version

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	flag.Parse()

	level := zerolog.InfoLevel
	if lvl := pluginsdk.GetLogLevel(); lvl != "" {
		if parsed, err := zerolog.ParseLevel(lvl); err == nil {
			level = parsed
		}
	}

	logger := pluginsdk.NewPluginLogger(plugin.Name, version, level, nil)

	pricingClient, err := pricing.NewClient(logger)
	if err != nil {
		logger.Error().Err(err).Msg("failed to initialize pricing client")
		return fmt.Errorf("initialize pricing client: %w", err)
	}

	logger.Info().Msg("plugin started")

	port := pluginsdk.ParsePortFlag()
	if port == 0 {
		port = pluginsdk.GetPort()
	}
	if port == 0 {
		port = parseDeprecatedPort(logger)
	}

	if port > 0 {
		logger.Debug().Int("port", port).Msg("using configured port")
	} else {
		logger.Debug().Msg("using ephemeral port")
	}

	gcpPlugin := plugin.NewGCPPublicPlugin(pricingClient)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		logger.Info().Msg("received shutdown signal")
		cancel()
	}()

	config := pluginsdk.ServeConfig{
		Plugin:     gcpPlugin,
		Port:       port,
		PluginInfo: plugin.Info(version),
		Logger:     &logger,
	}
	if strings.ToLower(os.Getenv("FINFOCUS_PLUGIN_WEB_ENABLED")) == "true" {
		config.Web = pluginsdk.WebConfig{Enabled: true}
		logger.Info().Msg("web serving enabled with multi-protocol support")
	}

	err = pluginsdk.Serve(ctx, config)
	if err != nil {
		logger.Error().Err(err).Msg("server error")
		return fmt.Errorf("serve plugin: %w", err)
	}

	return nil
}

func parseDeprecatedPort(logger zerolog.Logger) int {
	portStr := os.Getenv("PORT")
	if portStr == "" {
		return 0
	}

	logger.Warn().
		Str("env_var", "PORT").
		Str("replacement", "FINFOCUS_PLUGIN_PORT").
		Msg("PORT environment variable is deprecated, use FINFOCUS_PLUGIN_PORT instead")

	portVal, err := strconv.Atoi(portStr)
	switch {
	case err == nil && portVal > 0 && portVal <= 65535:
		return portVal
	case err == nil:
		logger.Warn().Int("port", portVal).Msg("PORT value out of valid range (1-65535)")
	default:
		logger.Warn().Str("port_raw", portStr).Err(err).Msg("failed to parse PORT")
	}

	return 0
}
