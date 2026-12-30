package catalog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeGcloud puts a gcloud on PATH that answers with the given shell commands.
func fakeGcloud(t *testing.T, token, project string) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\ncase \"$1\" in\nauth) " + token + " ;;\nconfig) " + project + " ;;\nesac\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "gcloud"), []byte(script), 0o700))
	t.Setenv("PATH", dir)
}

func TestLogin_Configured_ReturnsTokenAndProject(t *testing.T) {
	fakeGcloud(t, "echo "+testToken, "echo example-project")
	login, err := GcloudLogin(t.Context())
	require.NoError(t, err)
	assert.Equal(t, Login{Token: testToken, Project: "example-project"}, login)
}

func TestLogin_MissingSetup_NamesTheFix(t *testing.T) {
	t.Run("not installed", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		_, err := GcloudLogin(t.Context())
		assert.ErrorContains(t, err, "https://cloud.google.com/sdk/docs/install")
	})
	t.Run("not signed in", func(t *testing.T) {
		fakeGcloud(t, "echo 'no active account' >&2; exit 1", "echo example-project")
		_, err := GcloudLogin(t.Context())
		require.ErrorContains(t, err, "gcloud auth login")
		assert.ErrorContains(t, err, "no active account")
	})
	t.Run("no project", func(t *testing.T) {
		fakeGcloud(t, "echo "+testToken, "echo '(unset)' >&2")
		_, err := GcloudLogin(t.Context())
		require.ErrorContains(t, err, "gcloud config set project")
		assert.NotContains(t, err.Error(), testToken)
	})
}
