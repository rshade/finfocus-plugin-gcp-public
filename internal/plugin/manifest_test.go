package plugin

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/registry"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/rshade/finfocus-plugin-gcp-public/internal/pricing"
)

var updateManifest = flag.Bool(
	"update-manifest",
	false,
	"rewrite manifest.json and manifest.yaml from the plugin's code",
)

func expectedManifest() *pbc.PluginManifest {
	info := Info(Version)

	capabilities := make([]string, 0, len(info.Capabilities))
	for _, capability := range info.Capabilities {
		capabilities = append(capabilities, registry.ManifestCapabilityName(capability))
	}

	free := pricing.FreeResources()
	resourceTypes := []string{typeComputeInstance}
	for _, resource := range free {
		resourceTypes = append(resourceTypes, resource.Canonical)
	}
	slices.Sort(resourceTypes)

	return &pbc.PluginManifest{
		Metadata: &pbc.PluginMetadata{
			Name:        info.Name,
			Version:     info.Version,
			Description: "Estimates GCP resource costs from Google Cloud public pricing",
			Author:      "Richard Shade",
			Repository:  "https://github.com/rshade/finfocus-plugin-gcp-public",
			License:     "Apache-2.0",
			Keywords:    []string{"finfocus", "cost", "plugin", "gcp"},
		},
		Specification: &pbc.PluginSpecification{
			SpecVersion:        strings.TrimPrefix(info.SpecVersion, "v"),
			SupportedProviders: info.Providers,
			SupportedResources: map[string]*pbc.ProviderResources{
				providerGCP: {ResourceTypes: resourceTypes},
			},
			Capabilities: capabilities,
			ServiceDefinition: &pbc.ServiceDefinition{
				ServiceName: "CostSourceService",
				PackageName: "finfocus.v1",
				Methods:     []string{"Name", "Supports", "GetProjectedCost", "GetPluginInfo"},
			},
		},
		Installation: &pbc.InstallationSpec{
			InstallationMethod: pbc.InstallationMethod_INSTALLATION_METHOD_BINARY,
		},
	}
}

func TestManifest_CommittedFiles_MatchPlugin(t *testing.T) {
	want := expectedManifest()
	for name, marshal := range map[string]func(*pbc.PluginManifest) ([]byte, error){
		"manifest.json": pluginsdk.MarshalManifestJSON,
		"manifest.yaml": pluginsdk.MarshalManifestYAML,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("..", "..", name)
			if *updateManifest {
				require.NoError(t, pluginsdk.SaveManifest(path, want))
			}

			got, err := os.ReadFile(path)
			require.NoError(t, err)
			wantBytes, err := marshal(want)
			require.NoError(t, err)
			assert.Equal(t, string(wantBytes), string(got),
				"regenerate with: go test ./internal/plugin -run TestManifest_CommittedFiles -update-manifest")
		})
	}
}

func TestManifest_CommittedJSON_PassesRegistryValidation(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "manifest.json"))
	require.NoError(t, err)
	require.NoError(t, registry.ValidatePluginManifest(data))
}

// The SDK answers some unlisted RPCs itself with a fallback, so an RPC counts
// as served only when the plugin type implements it without Unimplemented.
func TestManifest_Methods_MatchServedRPCs(t *testing.T) {
	listed := expectedManifest().GetSpecification().GetServiceDefinition().GetMethods()
	p := reflect.ValueOf(newTestPlugin(t))

	var served []string
	for _, name := range registry.AllServiceMethods() {
		if name == "GetPluginInfo" || implementsRPC(p, name) {
			served = append(served, name)
		}
	}
	assert.ElementsMatch(t, served, listed)
}

func implementsRPC(p reflect.Value, name string) bool {
	method := p.MethodByName(name)
	if !method.IsValid() {
		return false
	}
	if method.Type().NumIn() == 0 {
		return true
	}
	out := method.Call([]reflect.Value{
		reflect.ValueOf(context.Background()),
		reflect.New(method.Type().In(1).Elem()),
	})
	err, _ := reflect.TypeAssert[error](out[len(out)-1])
	return status.Code(err) != codes.Unimplemented
}
