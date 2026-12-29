package internal_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"text/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

// TestGoreleaserAssetNameFormat validates that goreleaser output asset names
// match the patterns expected by finfocus registry installer (github.go buildAssetPatterns).
//
// This test reads the actual .goreleaser.yaml template, renders it for each
// OS/arch combination, and verifies each rendered filename appears in the set
// of patterns that ../finfocus/internal/registry/github.go would generate.
//
// This prevents regressions like dashes in the template or OS names like "Macos"
// that the installer never tries.
func TestGoreleaserAssetNameFormat(t *testing.T) {
	// Read the actual .goreleaser.yaml
	goreleaserPath := filepath.Join("..", ".goreleaser.yaml")
	data, err := os.ReadFile(goreleaserPath)
	require.NoError(t, err, "should read .goreleaser.yaml")

	// Parse YAML
	var config struct {
		ProjectName string `yaml:"project_name"`
		Archives    []struct {
			NameTemplate   string   `yaml:"name_template"`
			Formats        []string `yaml:"formats"`
			FormatOverride []struct {
				Goos    string   `yaml:"goos"`
				Formats []string `yaml:"formats"`
			} `yaml:"format_overrides"`
		} `yaml:"archives"`
	}
	err = yaml.Unmarshal(data, &config)
	require.NoError(t, err, "should parse .goreleaser.yaml as YAML")

	require.NotEmpty(t, config.ProjectName, "project_name must be set")
	require.Len(t, config.Archives, 1, "should have exactly one archives section")

	archive := config.Archives[0]
	require.NotEmpty(t, archive.NameTemplate, "name_template must be set")

	// Parse the template with title-casing function
	titleCaser := cases.Title(language.Und)
	nameTemplate, err := template.New("archive").Funcs(template.FuncMap{
		"title": titleCaser.String,
	}).Parse(archive.NameTemplate)
	require.NoError(t, err, "should parse name_template as valid Go template")

	// Test cases: OS, Arch, and versions (with and without 'v' prefix)
	type testCase struct {
		goos    string
		goarch  string
		version string
		desc    string
	}

	cases := []testCase{
		{goos: "linux", goarch: "amd64", version: "v0.1.0", desc: "linux amd64 with v"},
		{goos: "linux", goarch: "amd64", version: "0.1.0", desc: "linux amd64 without v"},
		{goos: "linux", goarch: "arm64", version: "v0.1.0", desc: "linux arm64 with v"},
		{goos: "linux", goarch: "arm64", version: "0.1.0", desc: "linux arm64 without v"},
		{goos: "darwin", goarch: "amd64", version: "v0.1.0", desc: "darwin amd64 with v"},
		{goos: "darwin", goarch: "amd64", version: "0.1.0", desc: "darwin amd64 without v"},
		{goos: "darwin", goarch: "arm64", version: "v0.1.0", desc: "darwin arm64 with v"},
		{goos: "darwin", goarch: "arm64", version: "0.1.0", desc: "darwin arm64 without v"},
		{goos: "windows", goarch: "amd64", version: "v0.1.0", desc: "windows amd64 with v"},
		{goos: "windows", goarch: "amd64", version: "0.1.0", desc: "windows amd64 without v"},
		{goos: "windows", goarch: "arm64", version: "v0.1.0", desc: "windows arm64 with v"},
		{goos: "windows", goarch: "arm64", version: "0.1.0", desc: "windows arm64 without v"},
	}

	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			// Render the template
			vars := map[string]any{
				"ProjectName": config.ProjectName,
				"Version":     tc.version,
				"Os":          tc.goos,
				"Arch":        tc.goarch,
			}

			buf := bytes.Buffer{}
			err := nameTemplate.Execute(&buf, vars)
			require.NoError(t, err, "should render template")

			baseName := buf.String()
			require.NotEmpty(t, baseName, "rendered name must not be empty")

			formats := archive.Formats
			for _, override := range archive.FormatOverride {
				if override.Goos == tc.goos {
					formats = override.Formats
				}
			}
			// The installer extracts zip on Windows and tar.gz elsewhere.
			ext := ".tar.gz"
			if tc.goos == "windows" {
				ext = ".zip"
			}
			require.Equal(t, []string{strings.TrimPrefix(ext, ".")}, formats)

			// Final asset name with extension
			assetName := baseName + ext

			// Generate installer patterns (from ../finfocus/internal/registry/github.go buildAssetPatterns)
			patterns := buildAssetPatternsForTest(config.ProjectName, tc.version, tc.goos, tc.goarch, ext)

			// Verify the asset name matches at least one pattern
			assert.True(t, slices.Contains(patterns, assetName),
				"rendered asset name %q should match one of installer patterns:\n%v",
				assetName, patterns)
		})
	}
}

// buildAssetPatternsForTest is a local copy of the logic from
// ../finfocus/internal/registry/github.go buildAssetPatterns.
// It generates the set of filenames the installer would try to match.
func buildAssetPatternsForTest(projectName, version, goos, goarch, ext string) []string {
	// OS name variations (from buildAssetPatterns)
	osNames := []string{goos} // lowercase: linux, darwin, windows

	// Title-case (Linux, Darwin, Windows)
	if len(goos) > 0 {
		osNames = append(osNames, strings.ToUpper(goos[:1])+goos[1:])
	}

	// Darwin-specific variants
	if goos == "darwin" {
		osNames = append(osNames, "Darwin", "macos", "macOS", "MacOS")
	}

	// Architecture variations
	archNames := []string{goarch} // amd64, arm64

	if goarch == "amd64" {
		archNames = append(archNames, "x86_64", "X86_64", "AMD64")
	}
	if goarch == "arm64" {
		archNames = append(archNames, "ARM64", "aarch64", "AARCH64")
	}

	// Version variations (with and without v prefix)
	versions := []string{version}
	if v, ok := strings.CutPrefix(version, "v"); ok {
		versions = append(versions, v)
	} else {
		versions = append(versions, "v"+version)
	}

	// Generate all combinations (matching buildAssetPatterns cartesian product)
	var patterns []string
	for _, ver := range versions {
		for _, osName := range osNames {
			for _, arch := range archNames {
				pattern := projectName + "_" + ver + "_" + osName + "_" + arch + ext
				patterns = append(patterns, pattern)
			}
		}
	}

	return patterns
}
