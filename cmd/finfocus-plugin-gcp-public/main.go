package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/rs/zerolog"
	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"

	"github.com/rshade/finfocus-plugin-gcp-public/internal/catalog"
	"github.com/rshade/finfocus-plugin-gcp-public/internal/plugin"
	"github.com/rshade/finfocus-plugin-gcp-public/internal/pricing"
)

// version is overridden by GoReleaser through -X main.version.
var version = plugin.Version

const updatePricesCommand = "update-prices"

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	flag.Parse()

	logger := newLogger()

	switch command := flag.Arg(0); command {
	case "":
		return serve(logger)
	case updatePricesCommand:
		return updatePrices(logger)
	default:
		err := fmt.Errorf("unknown command %q, the only command is %s", command, updatePricesCommand)
		logger.Error().Msg(err.Error())
		return err
	}
}

func newLogger() zerolog.Logger {
	level := zerolog.InfoLevel
	if lvl := pluginsdk.GetLogLevel(); lvl != "" {
		if parsed, err := zerolog.ParseLevel(lvl); err == nil {
			level = parsed
		}
	}
	return pluginsdk.NewPluginLogger(plugin.Name, version, level, nil)
}

// updatePrices downloads Google's price lists with the user's gcloud login.
func updatePrices(logger zerolog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := func() error {
		dir, err := catalog.DefaultDir()
		if err != nil {
			return err
		}
		login, err := catalog.GcloudLogin(ctx)
		if err != nil {
			return err
		}
		if err = catalog.NewDownloader(login, logger).Update(ctx, dir); err != nil {
			return err
		}
		logger.Info().Str("folder", dir).Msg("prices are up to date")
		return nil
	}()
	if err != nil {
		logger.Error().Msg("prices not updated: " + err.Error())
	}
	return err
}

// loadPrices reads the saved lists. FinFocus core shows only the message of the
// last log line, so the fix comes in the message and before the details.
func loadPrices(logger zerolog.Logger) (*pricing.Client, error) {
	dir, err := catalog.DefaultDir()
	if err != nil {
		logger.Error().Msg(err.Error())
		return nil, err
	}
	client, err := pricing.Load(dir, logger)
	if err == nil {
		return client, nil
	}

	problem := err
	for _, known := range []error{catalog.ErrNotDownloaded, catalog.ErrDamaged} {
		if errors.Is(err, known) {
			problem = known
		}
	}
	executable, pathErr := os.Executable()
	if pathErr != nil {
		executable = os.Args[0]
	}
	logger.Error().
		Str("details", err.Error()).
		Msgf("%s, download it with: %s %s", problem, quotePath(executable), updatePricesCommand)
	return nil, err
}

// quotePath lets a path with a space survive a paste into a shell.
func quotePath(path string) string {
	if strings.Contains(path, " ") {
		return `"` + path + `"`
	}
	return path
}

func serve(logger zerolog.Logger) error {
	pricingClient, err := loadPrices(logger)
	if err != nil {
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
