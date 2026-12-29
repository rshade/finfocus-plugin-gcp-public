package internal_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/rshade/finfocus-plugin-gcp-public/internal/plugin"
)

// releasePleasePackage is the whole "." package: aws-public's settings plus
// package-name, include-component-in-tag, initial-version and extra-files.
const releasePleasePackage = `{
  "release-type": "go",
  "bump-minor-pre-major": true,
  "bump-patch-for-minor-pre-major": true,
  "changelog-path": "CHANGELOG.md",
  "draft": false,
  "prerelease": false,
  "changelog-sections": [
    {"type": "feat", "section": "Features", "hidden": false},
    {"type": "fix", "section": "Bug Fixes", "hidden": false},
    {"type": "docs", "section": "Documentation", "hidden": false},
    {"type": "chore", "section": "Miscellaneous", "hidden": true},
    {"type": "test", "section": "Tests", "hidden": true}
  ],
  "package-name": "finfocus-plugin-gcp-public",
  "include-component-in-tag": false,
  "initial-version": "0.1.0",
  "extra-files": [
    "internal/plugin/version.go",
    {"type": "json", "path": "manifest.json", "jsonpath": "$.metadata.version"},
    {"type": "yaml", "path": "manifest.yaml", "jsonpath": "$.metadata.version"}
  ]
}`

func readRepoFile(t *testing.T, elem ...string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(append([]string{".."}, elem...)...))
	require.NoError(t, err)
	return string(data)
}

func parseYAML(t *testing.T, content string) map[string]any {
	t.Helper()
	var parsed map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(content), &parsed))
	return parsed
}

func workflows(t *testing.T) map[string]string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", ".github", "workflows", "*.y*ml"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)
	contents := make(map[string]string, len(paths))
	for _, path := range paths {
		name := filepath.Base(path)
		contents[name] = readRepoFile(t, ".github", "workflows", name)
	}
	return contents
}

func TestReleasePleaseConfig_MatchesFamilyStandard(t *testing.T) {
	var config map[string]any
	require.NoError(t, json.Unmarshal([]byte(readRepoFile(t, "release-please-config.json")), &config))
	for key := range config {
		assert.Contains(t, []string{"$schema", "packages"}, key, "top-level keys change every package")
	}

	var want map[string]any
	require.NoError(t, json.Unmarshal([]byte(releasePleasePackage), &want))
	assert.Equal(t, map[string]any{".": want}, config["packages"])
}

func TestReleasePleaseManifest_VersionIsUnreleasedOrAtLeast010(t *testing.T) {
	version := releasedVersion(t)
	if version == "0.0.0" {
		return
	}
	match := regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$`).FindStringSubmatch(version)
	require.NotNil(t, match, "%q is not MAJOR.MINOR.PATCH", version)
	assert.False(t, match[1] == "0" && match[2] == "0", "%q is below the first release, 0.1.0", version)
}

func TestPluginVersion_MatchesReleaseManifestAndIsAnnotated(t *testing.T) {
	assert.Equal(t, releasedVersion(t), plugin.Version)

	annotated := regexp.MustCompile(`(?m)^const Version = "([^"]+)" // x-release-please-version$`)
	match := annotated.FindStringSubmatch(readRepoFile(t, "internal", "plugin", "version.go"))
	require.NotNil(t, match, "release-please bumps only an annotated line")
	assert.Equal(t, plugin.Version, match[1])
}

func releasedVersion(t *testing.T) string {
	t.Helper()
	var manifest map[string]string
	require.NoError(t, json.Unmarshal([]byte(readRepoFile(t, ".release-please-manifest.json")), &manifest))
	require.Len(t, manifest, 1)
	require.Contains(t, manifest, ".")
	return manifest["."]
}

func TestGoreleaserConfig_ShipsArchivesAndChecksumsOnly(t *testing.T) {
	config := parseYAML(t, readRepoFile(t, ".goreleaser.yaml"))
	for _, section := range []string{
		"dockers", "dockers_v2", "docker_manifests", "homebrew_casks", "brews", "nfpms",
	} {
		assert.NotContains(t, config, section)
	}
	assert.NotEmpty(t, config["archives"])
	assert.Contains(t, config, "checksum")
	assert.Equal(t, "finfocus-plugin-gcp-public", config["project_name"])
}

// FinFocus core finds a release asset by platform and verifies it against
// checksums.txt, so each of these values is part of the install contract.
func TestGoreleaserConfig_BuildsWhatTheInstallerExpects(t *testing.T) {
	var config struct {
		Builds []struct {
			Main    string   `yaml:"main"`
			Binary  string   `yaml:"binary"`
			Goos    []string `yaml:"goos"`
			Goarch  []string `yaml:"goarch"`
			Ldflags []string `yaml:"ldflags"`
		} `yaml:"builds"`
		Checksum struct {
			NameTemplate string `yaml:"name_template"`
			Algorithm    string `yaml:"algorithm"`
		} `yaml:"checksum"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(readRepoFile(t, ".goreleaser.yaml")), &config))

	require.Len(t, config.Builds, 1)
	build := config.Builds[0]
	assert.Equal(t, "./cmd/finfocus-plugin-gcp-public", build.Main)
	assert.Equal(t, "finfocus-plugin-gcp-public", build.Binary)
	assert.ElementsMatch(t, []string{"linux", "darwin", "windows"}, build.Goos)
	assert.ElementsMatch(t, []string{"amd64", "arm64"}, build.Goarch)
	assert.Contains(t, strings.Join(build.Ldflags, " "), "-X main.version={{ .Version }}")
	assert.Equal(t, "checksums.txt", config.Checksum.NameTemplate)
	assert.Equal(t, "sha256", config.Checksum.Algorithm)
}

func TestGoreleaserConfig_UsesCurrentKeysAndTemplateFields(t *testing.T) {
	content := readRepoFile(t, ".goreleaser.yaml")
	assert.NotRegexp(t, `(?m)^[\s-]*format:`, content, "deprecated: use formats")
	assert.NotRegexp(t, `\.Dirty\b`, content, "undefined template field: use .GitTreeState")
}

func TestGoreleaserConfig_KeepsReleasePleaseNotes(t *testing.T) {
	assert.NotContains(t, parseYAML(t, readRepoFile(t, ".goreleaser.yaml")), "release",
		"the defaults publish to Release Please's release and keep its notes")
}

func TestReleaseFiles_NeverUsePulumicostName(t *testing.T) {
	files := workflows(t)
	files[".goreleaser.yaml"] = readRepoFile(t, ".goreleaser.yaml")
	files["release-please-config.json"] = readRepoFile(t, "release-please-config.json")
	for name, content := range files {
		assert.NotContains(t, strings.ToLower(content), "pulumicost", name)
	}
}

func TestWorkflows_AvoidBrokenReleasePatterns(t *testing.T) {
	for name, content := range workflows(t) {
		t.Run(name, func(t *testing.T) {
			assert.NotContains(t, content, "docker/build-push-action")
			assert.NotContains(t, content, "--rm-dist")
			assert.NotContains(t, content, "google-apis/release-please-action")

			if triggers, ok := parseYAML(t, content)["on"].(map[string]any); ok {
				if push, isMap := triggers["push"].(map[string]any); isMap {
					assert.NotContains(t, push, "tags", "release-please tags never fire this trigger")
				}
			}
		})
	}
}

func TestWorkflows_UseSupportedActionMajors(t *testing.T) {
	oldest := map[string]int{
		"actions/checkout":                 7,
		"goreleaser/goreleaser-action":     7,
		"googleapis/release-please-action": 5,
	}
	uses := regexp.MustCompile(`(?m)^[\s-]*uses:\s*["']?([^@\s"']+)@(\S+?)["']?(?:\s+#\s*(\S+))?\s*$`)
	major := regexp.MustCompile(`^v(\d+)(?:\.|$)`)
	seen := map[string]bool{}

	for name, content := range workflows(t) {
		for _, match := range uses.FindAllStringSubmatch(content, -1) {
			minimum, checked := oldest[match[1]]
			if !checked {
				continue
			}
			seen[match[1]] = true
			version := major.FindStringSubmatch(match[2])
			if version == nil {
				// A commit pin names its version in the trailing comment.
				version = major.FindStringSubmatch(match[3])
			}
			if !assert.NotNil(t, version, "%s: %s has no readable version", name, match[0]) {
				continue
			}
			got, err := strconv.Atoi(version[1])
			require.NoError(t, err)
			assert.GreaterOrEqual(t, got, minimum, "%s: %s", name, match[1])
		}
	}
	for action := range oldest {
		assert.True(t, seen[action], "no workflow uses %s", action)
	}
}

func TestReleaseWorkflow_TriggersAndPermissions(t *testing.T) {
	content := readRepoFile(t, ".github", "workflows", "release.yml")
	workflow := parseYAML(t, content)

	assert.Equal(t, map[string]any{"contents": "write"}, workflow["permissions"])
	jobs, ok := workflow["jobs"].(map[string]any)
	require.True(t, ok)
	for name, job := range jobs {
		assert.NotContains(t, job, "permissions", "job %s must not widen the workflow permissions", name)
	}

	triggers, ok := workflow["on"].(map[string]any)
	require.True(t, ok)
	assert.Len(t, triggers, 2)
	assert.Equal(t, map[string]any{"types": []any{"created"}}, triggers["release"])
	dispatch, ok := triggers["workflow_dispatch"].(map[string]any)
	require.True(t, ok)
	inputs, ok := dispatch["inputs"].(map[string]any)
	require.True(t, ok)
	tag, ok := inputs["tag"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, true, tag["required"])

	assert.Contains(t, content, "args: release --clean")
	assert.Contains(t, content, "fetch-depth: 0")
	assert.Equal(t, []string{"secrets.GITHUB_TOKEN"}, secretsIn(content))
}

// The mise pin is newer than go.mod's language version, so setup-go with
// go-version-file would build release binaries on an older toolchain.
func TestReleaseWorkflow_InstallsGoThroughMise(t *testing.T) {
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct {
				Uses string            `yaml:"uses"`
				With map[string]string `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	content := readRepoFile(t, ".github", "workflows", "release.yml")
	require.NoError(t, yaml.Unmarshal([]byte(content), &workflow))

	installsGo := false
	for _, job := range workflow.Jobs {
		for _, step := range job.Steps {
			assert.NotContains(t, step.Uses, "actions/setup-go")
			if !strings.HasPrefix(step.Uses, "jdx/mise-action@") {
				continue
			}
			tools, limited := step.With["install_args"]
			if !limited || slices.Contains(strings.Fields(tools), "go") {
				installsGo = true
			}
		}
	}
	assert.True(t, installsGo, "release.yml must install Go with jdx/mise-action")
}

// GoReleaser rejects a tag that is not semver, and picks a tag by sort order
// when a commit carries two, so the workflow must check the tag and pass it on.
func TestReleaseWorkflow_ChecksAndPassesTheTag(t *testing.T) {
	var workflow struct {
		Jobs map[string]struct {
			Env   map[string]string `yaml:"env"`
			Steps []struct {
				Run  string            `yaml:"run"`
				Uses string            `yaml:"uses"`
				With map[string]string `yaml:"with"`
				Env  map[string]string `yaml:"env"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	content := readRepoFile(t, ".github", "workflows", "release.yml")
	require.NoError(t, yaml.Unmarshal([]byte(content), &workflow))

	job, ok := workflow.Jobs["goreleaser"]
	require.True(t, ok)
	assert.Equal(t, "${{ inputs.tag || github.event.release.tag_name }}", job.Env["RELEASE_TAG"])

	guard := regexp.MustCompile(`! "\$RELEASE_TAG" =~ (\S+) \]\]; then\s[^}]*exit 1`)
	checked, released := false, false
	for _, step := range job.Steps {
		if match := guard.FindStringSubmatch(step.Run); match != nil {
			accepts := regexp.MustCompile(match[1])
			assert.True(t, accepts.MatchString("v0.1.0"))
			for _, tag := range []string{"0.1.0", "v0.1", "finfocus-plugin-gcp-public-v0.1.0"} {
				assert.False(t, accepts.MatchString(tag), "%s must be rejected", tag)
			}
			checked = true
		}
		if strings.HasPrefix(step.Uses, "actions/checkout@") {
			assert.Equal(t, "refs/tags/${{ env.RELEASE_TAG }}", step.With["ref"])
		}
		if strings.HasPrefix(step.Uses, "goreleaser/goreleaser-action@") {
			assert.True(t, checked, "the tag check must run before GoReleaser")
			assert.Equal(t, "${{ env.RELEASE_TAG }}", step.Env["GORELEASER_CURRENT_TAG"])
			released = true
		}
	}
	assert.True(t, checked, "release.yml must reject a tag that is not vX.Y.Z")
	assert.True(t, released, "release.yml must run GoReleaser")
}

func TestReleasePleaseWorkflow_TriggersPermissionsAndToken(t *testing.T) {
	content := readRepoFile(t, ".github", "workflows", "release-please.yml")
	workflow := parseYAML(t, content)

	assert.Equal(t, map[string]any{
		"contents": "write", "issues": "write", "pull-requests": "write",
	}, workflow["permissions"])
	assert.Equal(t, map[string]any{
		"push":              map[string]any{"branches": []any{"main"}},
		"workflow_dispatch": nil,
	}, workflow["on"])
	assert.Equal(t, []string{"secrets.RELEASE_PLEASE_TOKEN"}, secretsIn(content))
	assert.Regexp(t, `(?m)^\s+token: \$\{\{ secrets\.RELEASE_PLEASE_TOKEN \}\}$`, content,
		"a fallback never helps: an expired token is not empty")
}

func secretsIn(content string) []string {
	return regexp.MustCompile(`secrets\.\w+`).FindAllString(content, -1)
}

func TestChecks_CannotHideFailures(t *testing.T) {
	assert.Contains(t, readRepoFile(t, ".github", "workflows", "test.yml"), "run: govulncheck ./...")
	assert.NotRegexp(t, `\|\|\s*(true|:)|2>\s*/dev/null|(?m)^\t@?-`, readRepoFile(t, "Makefile"))
	for name, content := range workflows(t) {
		assert.NotContains(t, content, "continue-on-error", name)
		assert.NotRegexp(t, `\|\|\s*(true|:)|2>\s*/dev/null`, content, name)
	}
}

func TestMarkdownlint_IgnoresGeneratedChangelog(t *testing.T) {
	assert.Contains(t, readRepoFile(t, ".markdownlint-cli2.jsonc"), `"CHANGELOG.md"`)
}
