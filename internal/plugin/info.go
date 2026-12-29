package plugin

import (
	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// Name is the plugin's registry name. FinFocus core routes on it, so it must
// equal the name the plugin is installed under.
const Name = "gcp-public"

const providerGCP = "gcp"

// Info is the plugin's identity and capabilities. Capabilities are explicit
// because the SDK otherwise infers actual costs and pricing specs from methods
// that the Plugin interface requires but this plugin does not implement.
func Info(version string) *pluginsdk.PluginInfo {
	return &pluginsdk.PluginInfo{
		Name:         Name,
		Version:      version,
		SpecVersion:  pluginsdk.SpecVersion,
		Providers:    []string{providerGCP},
		Metadata:     map[string]string{"type": "public-pricing-fallback"},
		Capabilities: []pbc.PluginCapability{pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS},
	}
}
