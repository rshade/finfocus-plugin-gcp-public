package main

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/rshade/finfocus-plugin-gcp-public/internal/plugin"
)

const startupTimeout = 10 * time.Second

const runMainEnv = "GCP_PUBLIC_TEST_RUN_MAIN"

// recordedPrices is an absolute path, because Go ignores a relative cache folder.
// os.UserCacheDir reads XDG_CACHE_HOME on Linux, where CI runs.
var recordedPrices = func() string {
	path, err := filepath.Abs("../../internal/catalog/testdata")
	if err != nil {
		panic(err)
	}
	return path
}()

// TestMain lets the test binary act as the plugin. A plugin built by a child
// "go build" is invisible to the go test cache, which would then report a stale
// pass after main.go changes.
func TestMain(m *testing.M) {
	if os.Getenv(runMainEnv) != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

// pluginEnv drops port variables, so a port set in the developer's shell
// doesn't make every test bind the same one.
func pluginEnv() []string {
	var env []string
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "FINFOCUS_PLUGIN_") && !strings.HasPrefix(entry, "PORT=") {
			env = append(env, entry)
		}
	}
	return append(env, runMainEnv+"=1", "XDG_CACHE_HOME="+recordedPrices)
}

type runningPlugin struct {
	cmd    *exec.Cmd
	stdout *bufio.Reader
	stderr *bytes.Buffer
	port   string
}

func startPlugin(t *testing.T, binary string, env ...string) *runningPlugin {
	t.Helper()
	return startCommand(t, exec.CommandContext(t.Context(), binary), env...)
}

func startCommand(t *testing.T, cmd *exec.Cmd, env ...string) *runningPlugin {
	t.Helper()
	cmd.Env = append(pluginEnv(), env...)
	stderr := &bytes.Buffer{}
	cmd.Stderr = stderr
	pipe, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	timer := time.AfterFunc(startupTimeout, func() { _ = cmd.Process.Kill() })
	t.Cleanup(func() {
		timer.Stop()
		_ = cmd.Process.Kill()
	})

	stdout := bufio.NewReader(pipe)
	line, err := stdout.ReadString('\n')
	require.NoError(t, err, "plugin must announce its port")
	require.Regexp(t, `^PORT=\d+\n$`, line)
	return &runningPlugin{
		cmd:    cmd,
		stdout: stdout,
		stderr: stderr,
		port:   strings.TrimSpace(strings.TrimPrefix(line, "PORT=")),
	}
}

func dialPlugin(t *testing.T, port string) pbc.CostSourceServiceClient {
	t.Helper()
	conn, err := grpc.NewClient("127.0.0.1:"+port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return pbc.NewCostSourceServiceClient(conn)
}

func servedInfo(t *testing.T, port string) (*pbc.NameResponse, *pbc.GetPluginInfoResponse) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), startupTimeout)
	defer cancel()
	client := dialPlugin(t, port)
	name, err := client.Name(ctx, &pbc.NameRequest{}, grpc.WaitForReady(true))
	require.NoError(t, err)
	info, err := client.GetPluginInfo(ctx, &pbc.GetPluginInfoRequest{})
	require.NoError(t, err)
	return name, info
}

func TestBinary_ServesPluginInfoAndShutsDownCleanly(t *testing.T) {
	testBinary, err := os.Executable()
	require.NoError(t, err)
	running := startPlugin(t, testBinary)

	name, info := servedInfo(t, running.port)
	want := plugin.Info(plugin.Version)
	assert.Equal(t, plugin.Name, name.GetName())
	assert.Equal(t, want.Name, info.GetName())
	assert.Equal(t, want.Version, info.GetVersion())
	assert.Equal(t, want.SpecVersion, info.GetSpecVersion())
	assert.Equal(t, want.Providers, info.GetProviders())
	assert.Equal(t, want.Capabilities, info.GetCapabilities())

	require.NoError(t, running.cmd.Process.Signal(syscall.SIGTERM))
	rest, err := io.ReadAll(running.stdout)
	require.NoError(t, err)
	assert.Empty(t, string(rest), "stdout must hold only the PORT line")
	assert.NoError(t, running.cmd.Wait(), "SIGTERM must exit 0")
}

func TestBinary_LinkerVersion_OverridesSourceVersion(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "plugin")
	build := exec.CommandContext(t.Context(), "go", "build", "-ldflags", "-X main.version=9.8.7", "-o", binary, ".")
	out, err := build.CombinedOutput()
	require.NoError(t, err, string(out))
	running := startPlugin(t, binary)

	_, info := servedInfo(t, running.port)
	assert.Equal(t, "9.8.7", info.GetVersion())
}

// BatchCost is answered by the SDK, which logs through ServeConfig.Logger.
func TestBinary_SDKLogs_UseThePluginLogger(t *testing.T) {
	tests := []struct {
		level    string
		wantLogs bool
	}{
		{level: "info", wantLogs: true},
		{level: "error", wantLogs: false},
	}
	for _, tt := range tests {
		t.Run(tt.level, func(t *testing.T) {
			testBinary, err := os.Executable()
			require.NoError(t, err)
			running := startPlugin(t, testBinary, "FINFOCUS_LOG_LEVEL="+tt.level)

			ctx, cancel := context.WithTimeout(t.Context(), startupTimeout)
			defer cancel()
			_, _ = dialPlugin(t, running.port).BatchCost(ctx, &pbc.BatchCostRequest{}, grpc.WaitForReady(true))

			require.NoError(t, running.cmd.Process.Signal(syscall.SIGTERM))
			require.NoError(t, running.cmd.Wait())
			logs := strings.TrimSpace(running.stderr.String())
			if !tt.wantLogs {
				assert.Empty(t, logs)
				return
			}
			assert.Contains(t, logs, "BatchCost")
			for line := range strings.Lines(logs) {
				assert.Contains(t, line, `"plugin_name":"gcp-public"`)
			}
		})
	}
}

// FinFocus core picks the port and passes it with --port.
func TestBinary_PortFlag_IsUsed(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	_, port, err := net.SplitHostPort(listener.Addr().String())
	require.NoError(t, err)
	require.NoError(t, listener.Close())

	testBinary, err := os.Executable()
	require.NoError(t, err)
	running := startCommand(t, exec.CommandContext(t.Context(), testBinary, "--port", port))
	assert.Equal(t, port, running.port)
}

// runToExit runs the plugin until it stops by itself.
func runToExit(t *testing.T, env []string, args ...string) (int, string, string) {
	t.Helper()
	testBinary, err := os.Executable()
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), startupTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, testBinary, args...)
	cmd.Env = append(pluginEnv(), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	_ = cmd.Run()
	require.NoError(t, ctx.Err(), "the plugin must exit by itself")
	return cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()
}

func TestBinary_NoUsablePriceList_ExitsOneAndNamesTheFix(t *testing.T) {
	testBinary, err := os.Executable()
	require.NoError(t, err)

	damaged := t.TempDir()
	folder := filepath.Join(damaged, "finfocus-plugin-gcp-public")
	require.NoError(t, os.Mkdir(folder, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "compute-engine-skus.json"), []byte("{"), 0o600))

	for name, tt := range map[string]struct{ cache, message string }{
		"never downloaded": {t.TempDir(), "no price list found"},
		"damaged":          {damaged, "price list is damaged"},
	} {
		t.Run(name, func(t *testing.T) {
			// The level must not hide the reason for the exit.
			code, stdout, stderr := runToExit(t, []string{"XDG_CACHE_HOME=" + tt.cache, "FINFOCUS_LOG_LEVEL=error"})
			assert.Equal(t, 1, code)
			assert.Empty(t, stdout)
			assert.Equal(t, 1, strings.Count(stderr, "\n"), stderr)
			assert.Contains(t, stderr, tt.message)
			assert.Contains(t, stderr, testBinary+" update-prices")
		})
	}
}

func TestBinary_UpdatePricesWithoutGcloud_ExitsOne(t *testing.T) {
	cache := t.TempDir()
	code, stdout, stderr := runToExit(t, []string{"XDG_CACHE_HOME=" + cache, "PATH=" + t.TempDir()}, "update-prices")
	assert.Equal(t, 1, code)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, "gcloud is not installed")
	assert.NotContains(t, stderr, "PORT=")
}

func TestBinary_UnknownCommand_ExitsOne(t *testing.T) {
	code, _, stderr := runToExit(t, nil, "update-price")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, "update-price")
}

func TestQuotePath_WithSpace_IsQuoted(t *testing.T) {
	assert.Equal(t, "/opt/plugin", quotePath("/opt/plugin"))
	assert.Equal(t, `"/my dir/plugin"`, quotePath("/my dir/plugin"))
}
