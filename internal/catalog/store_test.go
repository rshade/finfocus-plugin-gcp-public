package catalog

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fixtureDir = "testdata/" + dirName

type namedItem struct {
	Name string `json:"name"`
}

func TestRead_SavedList_ReturnsItemsAndDownloadTime(t *testing.T) {
	list, err := Read[namedItem](fixtureDir, MachineTypes)
	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, 12, 29, 12, 34, 0, 0, time.UTC), list.Downloaded)
	assert.Contains(t, list.Items, namedItem{Name: "n2-standard-4"})
}

func TestRead_UnusableFile_ReturnsError(t *testing.T) {
	_, err := Read[namedItem](t.TempDir(), MachineTypes)
	require.ErrorIs(t, err, ErrNotDownloaded)

	for name, content := range map[string]string{
		"empty file":       "",
		"cut off":          `{"downloaded":"2026-12-29T12:34:00Z","items":[{"name":"a"}`,
		"no items":         `{"downloaded":"2026-12-29T12:34:00Z","items":[]}`,
		"no download time": `{"items":[{"name":"a"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, MachineTypes), []byte(content), 0o600))
			_, readErr := Read[namedItem](dir, MachineTypes)
			require.ErrorIs(t, readErr, ErrDamaged)
			assert.ErrorContains(t, readErr, MachineTypes)
		})
	}
}
