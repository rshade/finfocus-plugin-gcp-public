// Package catalog downloads Google's public price lists with the user's gcloud
// login and keeps them, unchanged, in the user's cache folder.
package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Names of the saved lists.
const (
	ComputeSKUs  = "compute-engine-skus.json"
	StorageSKUs  = "cloud-storage-skus.json"
	SQLSKUs      = "cloud-sql-skus.json"
	MachineTypes = "compute-machine-types.json"
)

const (
	dirName  = "finfocus-plugin-gcp-public"
	dirMode  = 0o700
	fileMode = 0o600
)

var (
	// ErrNotDownloaded reports a list that is not on disk.
	ErrNotDownloaded = errors.New("no price list found")
	// ErrDamaged reports a saved list that cannot be used.
	ErrDamaged = errors.New("price list is damaged")
)

// List is a saved list. Items are Google's entries, joined from every page.
type List[T any] struct {
	Downloaded time.Time `json:"downloaded"`
	Items      []T       `json:"items"`
}

// DefaultDir returns the folder that holds the saved lists.
func DefaultDir() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("find the user cache folder: %w", err)
	}
	return filepath.Join(cache, dirName), nil
}

// Read loads one saved list. T picks the fields the caller needs.
func Read[T any](dir, name string) (*List[T], error) {
	path := filepath.Join(dir, name)
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("%w at %s", ErrNotDownloaded, path)
	case err != nil:
		return nil, fmt.Errorf("read price list: %w", err)
	}

	var list List[T]
	if err = json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrDamaged, path, err)
	}
	if len(list.Items) == 0 || list.Downloaded.IsZero() {
		return nil, fmt.Errorf("%w: %s has no entries or no download time", ErrDamaged, path)
	}
	return &list, nil
}

func write(path string, list List[json.RawMessage]) error {
	data, err := json.Marshal(list)
	if err != nil {
		return fmt.Errorf("encode %s: %w", filepath.Base(path), err)
	}
	if err = os.WriteFile(path, data, fileMode); err != nil {
		return fmt.Errorf("save price list: %w", err)
	}
	return nil
}
