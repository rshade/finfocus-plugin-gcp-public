package main

import (
	"context"
	"flag"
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

var version = "0.1.0-dev"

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

	logger := pluginsdk.NewPluginLogger("gcp-public", version, level, nil)

	pricingClient, err := pricing.NewClient(logger)
	if err != nil {
		logger.Error().Err(err).Msg("failed to initialize pricing client")
		return err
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

	gcpPlugin := plugin.NewGCPPublicPlugin(version, pricingClient, logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		logger.Info().Msg("received shutdown signal")
		cancel()
	}()

	webEnabled := strings.ToLower(os.Getenv("FINFOCUS_PLUGIN_WEB_ENABLED")) == "true"

	config := pluginsdk.ServeConfig{
		Plugin: gcpPlugin,
		Port:   port,
		PluginInfo: &pluginsdk.PluginInfo{
			Name:        "finfocus-plugin-gcp-public",
			Version:     version,
			SpecVersion: pluginsdk.SpecVersion,
			Providers:   []string{"gcp"},
			Metadata: map[string]string{
				"type": "public-pricing-fallback",
			},
		},
	}

	webConfig := parseWebConfig(webEnabled, logger)
	if webConfig.Enabled {
		config.Web = *webConfig
		logger.Info().Msg("web serving enabled with multi-protocol support")
	}

	err = pluginsdk.Serve(ctx, config)
	if err != nil {
		logger.Error().Err(err).Msg("server error")
		return err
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

func parseWebConfig(enabled bool, _ zerolog.Logger) *pluginsdk.WebConfig {
	if !enabled {
		return &pluginsdk.WebConfig{Enabled: false}
	}
	return &pluginsdk.WebConfig{Enabled: true}
}
