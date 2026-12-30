package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testToken     = "ya29.secret-token"
	zonesPath     = "/compute/v1/projects/example-project/zones"
	servicesReply = `{"services":[
		{"name":"services/6F81-5844-456A","serviceId":"6F81-5844-456A","displayName":"Compute Engine"},
		{"name":"services/95FF-2EF5-5EA1","serviceId":"95FF-2EF5-5EA1","displayName":"Cloud Storage"},
		{"name":"services/9662-B51E-5089","serviceId":"9662-B51E-5089","displayName":"Cloud SQL"}]}`
)

func newTestDownloader(t *testing.T, handler http.HandlerFunc, logs *bytes.Buffer) *Downloader {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	d := NewDownloader(Login{Token: testToken, Project: "example-project"}, zerolog.New(zerolog.SyncWriter(logs)))
	d.billingURL = server.URL
	d.computeURL = server.URL
	d.wait = func(context.Context, time.Duration) error { return nil }
	return d
}

func fixtureItems(t *testing.T, name string) []json.RawMessage {
	t.Helper()
	list, err := Read[json.RawMessage](fixtureDir, name)
	require.NoError(t, err)
	return list.Items
}

func reply(t *testing.T, w http.ResponseWriter, body any) {
	t.Helper()
	assert.NoError(t, json.NewEncoder(w).Encode(body))
}

// skuCounts is how many of the recorded SKUs each service serves, so that a
// list fetched from the wrong service is noticed.
var skuCounts = map[string]int{
	"/v1/services/6F81-5844-456A/skus": 29,
	"/v1/services/95FF-2EF5-5EA1/skus": 25,
	"/v1/services/9662-B51E-5089/skus": 22,
}

// googleStub answers like Google does, two pages per list. It serves the
// recorded Compute Engine SKUs for every service.
func googleStub(t *testing.T) http.HandlerFunc {
	t.Helper()
	skus := fixtureItems(t, ComputeSKUs)
	machines := fixtureItems(t, MachineTypes)
	return func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer "+testToken, r.Header.Get("Authorization"))
		second := r.URL.Query().Get("pageToken") == "page-2"
		switch {
		case r.URL.Path == "/v1/services":
			fmt.Fprint(w, servicesReply)
		case strings.HasSuffix(r.URL.Path, "/skus") && !second:
			reply(t, w, map[string]any{"skus": skus[:20], "nextPageToken": "page-2"})
		case strings.HasSuffix(r.URL.Path, "/skus"):
			reply(t, w, map[string]any{"skus": skus[20:skuCounts[r.URL.Path]], "nextPageToken": ""})
		case r.URL.Path == zonesPath && !second:
			reply(t, w, map[string]any{"items": []namedItem{{"us-central1-a"}}, "nextPageToken": "page-2"})
		case r.URL.Path == zonesPath:
			reply(t, w, map[string]any{"items": []namedItem{{"us-central1-b"}, {"us-central1-c"}}})
		case r.URL.Path == zonesPath+"/us-central1-a/machineTypes" && !second:
			reply(t, w, map[string]any{"items": machines[:5], "nextPageToken": "page-2"})
		case r.URL.Path == zonesPath+"/us-central1-a/machineTypes":
			reply(t, w, map[string]any{"items": machines[5:8]})
		case r.URL.Path == zonesPath+"/us-central1-b/machineTypes":
			reply(t, w, map[string]any{"items": machines[8:]})
		case r.URL.Path == zonesPath+"/us-central1-c/machineTypes":
			reply(t, w, map[string]any{"warning": map[string]string{"code": "NO_RESULTS_ON_PAGE"}})
		default:
			http.NotFound(w, r)
		}
	}
}

func TestUpdate_AllLists_SavesEveryPageUnchanged(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new", "folder")
	var logs bytes.Buffer
	require.NoError(t, newTestDownloader(t, googleStub(t), &logs).Update(t.Context(), dir))

	skus := fixtureItems(t, ComputeSKUs)
	for name, want := range map[string][]json.RawMessage{
		ComputeSKUs: skus, StorageSKUs: skus[:25], SQLSKUs: skus[:22], MachineTypes: fixtureItems(t, MachineTypes),
	} {
		list, err := Read[json.RawMessage](dir, name)
		require.NoError(t, err)
		assert.WithinDuration(t, time.Now(), list.Downloaded, time.Minute)
		require.Len(t, list.Items, len(want), name)
		for i := range want {
			assert.JSONEq(t, string(want[i]), string(list.Items[i]))
		}
	}
	assertOnlyLists(t, dir)
	assert.NotContains(t, logs.String(), testToken)
}

func assertOnlyLists(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	assert.ElementsMatch(t, []string{ComputeSKUs, StorageSKUs, SQLSKUs, MachineTypes}, names)
}

func TestUpdate_FailedDownload_KeepsOldFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{ComputeSKUs, StorageSKUs, SQLSKUs, MachineTypes} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("old"), 0o600))
	}
	google := googleStub(t)
	failing := func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "machineTypes") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		google(w, r)
	}
	require.Error(t, newTestDownloader(t, failing, &bytes.Buffer{}).Update(t.Context(), dir))

	assertOnlyLists(t, dir)
	for _, name := range []string{ComputeSKUs, StorageSKUs, SQLSKUs, MachineTypes} {
		content, err := os.ReadFile(filepath.Join(dir, name))
		require.NoError(t, err)
		assert.Equal(t, "old", string(content), name)
	}
}

func TestUpdate_IncompleteAnswer_Fails(t *testing.T) {
	tests := []struct {
		name, path, body, want string
	}{
		{"service missing", "/v1/services", `{"services":[]}`, "Compute Engine"},
		{"no SKUs", "/skus", `{"skus":[]}`, "empty"},
		{"no zones", "/zones", `{"items":[]}`, "empty"},
		{"no machine types", "/machineTypes", `{"items":[]}`, "empty"},
		{
			"partial zone", "/us-central1-b/machineTypes",
			`{"items":[{"name":"x"}],"warning":{"code":"UNREACHABLE","message":"zone is down"}}`, "zone is down",
		},
		{"not JSON", "/skus", `<html>`, "decode"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			google := googleStub(t)
			d := newTestDownloader(t, func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, tt.path) {
					fmt.Fprint(w, tt.body)
					return
				}
				google(w, r)
			}, &bytes.Buffer{})
			assert.ErrorContains(t, d.Update(t.Context(), t.TempDir()), tt.want)
		})
	}
}

func TestGet_TemporaryFailure_IsRetried(t *testing.T) {
	for _, code := range []int{429, 500, 502, 503, 504, 0} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			calls, waits := 0, []time.Duration{}
			d := newTestDownloader(t, func(w http.ResponseWriter, _ *http.Request) {
				calls++
				if calls > 3 {
					fmt.Fprint(w, servicesReply)
					return
				}
				if code == 0 {
					panic(http.ErrAbortHandler)
				}
				w.WriteHeader(code)
			}, &bytes.Buffer{})
			d.wait = func(_ context.Context, pause time.Duration) error {
				waits = append(waits, pause)
				return nil
			}
			var page servicesPage
			require.NoError(t, d.get(t.Context(), d.billingURL+"/v1/services", nil, &page))
			assert.Len(t, page.Services, 3)
			assert.Equal(t, []time.Duration{time.Second, 2 * time.Second, 4 * time.Second}, waits)
		})
	}
}

func TestGet_PermanentFailure_ReturnsGoogleMessage(t *testing.T) {
	tests := []struct {
		code, wantCalls int
	}{{403, 1}, {401, 1}, {503, 4}}
	for _, tt := range tests {
		calls := 0
		d := newTestDownloader(t, func(w http.ResponseWriter, _ *http.Request) {
			calls++
			w.WriteHeader(tt.code)
			fmt.Fprintf(w, `{"error":{"code":%d,"message":"Compute Engine API has not been used"}}`, tt.code)
		}, &bytes.Buffer{})
		err := d.get(t.Context(), d.billingURL+"/v1/services", nil, &servicesPage{})
		require.ErrorContains(t, err, fmt.Sprintf("HTTP %d: Compute Engine API has not been used", tt.code))
		assert.Equal(t, tt.wantCalls, calls)
	}
}

func TestGet_Failure_NeverShowsToken(t *testing.T) {
	var logs bytes.Buffer
	d := newTestDownloader(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}, &logs)
	rejected := d.get(t.Context(), d.billingURL+"/v1/services", nil, &servicesPage{})
	d.billingURL = "http://127.0.0.1:1"
	unreachable := d.get(t.Context(), d.billingURL+"/v1/services", nil, &servicesPage{})
	for _, err := range []error{rejected, unreachable} {
		require.Error(t, err)
		assert.NotContains(t, err.Error(), testToken)
	}
	assert.NotContains(t, logs.String(), testToken)
}

func TestGet_Cancelled_IsNotRetried(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	var logs bytes.Buffer
	d := newTestDownloader(t, func(_ http.ResponseWriter, r *http.Request) {
		cancel()
		<-r.Context().Done()
	}, &logs)
	require.ErrorIs(t, d.get(ctx, d.billingURL+"/v1/services", nil, &servicesPage{}), context.Canceled)
	assert.Empty(t, logs.String())
}
