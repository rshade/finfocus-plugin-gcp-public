package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

const (
	billingURL = "https://cloudbilling.googleapis.com"
	computeURL = "https://compute.googleapis.com"

	skuPageSize     = "5000"
	computePageSize = "500"
	parallelZones   = 8

	// noResultsWarning marks an empty page, which is normal.
	noResultsWarning = "NO_RESULTS_ON_PAGE"
)

// Downloader fetches Google's public lists with one login.
type Downloader struct {
	http       *http.Client
	login      Login
	logger     zerolog.Logger
	billingURL string
	computeURL string
	wait       func(context.Context, time.Duration) error
}

// NewDownloader returns a Downloader that reports progress to logger.
func NewDownloader(login Login, logger zerolog.Logger) *Downloader {
	return &Downloader{
		http:       &http.Client{Timeout: requestTimeout},
		login:      login,
		logger:     logger,
		billingURL: billingURL,
		computeURL: computeURL,
		wait:       sleep,
	}
}

type servicesPage struct {
	Services []struct {
		Name        string `json:"name"`
		DisplayName string `json:"displayName"`
	} `json:"services"`
	NextPageToken string `json:"nextPageToken"`
}

type skusPage struct {
	SKUs          []json.RawMessage `json:"skus"`
	NextPageToken string            `json:"nextPageToken"`
}

// computePage is a page of any Compute Engine list.
type computePage struct {
	Items         []json.RawMessage `json:"items"`
	NextPageToken string            `json:"nextPageToken"`
	Warning       struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"warning"`
}

// Update downloads every list and then replaces the saved ones. When a download
// fails, the saved lists stay as they were.
func (d *Downloader) Update(ctx context.Context, dir string) error {
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return fmt.Errorf("create the price folder: %w", err)
	}
	// Staging inside dir keeps the final renames on one file system.
	staging, err := os.MkdirTemp(dir, "update-*.tmp")
	if err != nil {
		return fmt.Errorf("create a temporary folder: %w", err)
	}
	return errors.Join(d.update(ctx, dir, staging), os.RemoveAll(staging))
}

func (d *Downloader) update(ctx context.Context, dir, staging string) error {
	services, err := d.services(ctx)
	if err != nil {
		return err
	}
	lists := []struct {
		file  string
		fetch func() ([]json.RawMessage, error)
	}{
		{ComputeSKUs, func() ([]json.RawMessage, error) { return d.skus(ctx, services, "Compute Engine") }},
		{StorageSKUs, func() ([]json.RawMessage, error) { return d.skus(ctx, services, "Cloud Storage") }},
		{SQLSKUs, func() ([]json.RawMessage, error) { return d.skus(ctx, services, "Cloud SQL") }},
		{MachineTypes, func() ([]json.RawMessage, error) { return d.machineTypes(ctx) }},
	}
	for _, list := range lists {
		items, fetchErr := list.fetch()
		if fetchErr != nil {
			return fmt.Errorf("download %s: %w", list.file, fetchErr)
		}
		if len(items) == 0 {
			return fmt.Errorf("download %s: Google returned an empty list", list.file)
		}
		saved := List[json.RawMessage]{Downloaded: time.Now().UTC(), Items: items}
		if err = write(filepath.Join(staging, list.file), saved); err != nil {
			return err
		}
		d.logger.Info().Str("file", list.file).Int("entries", len(items)).Msg("downloaded")
	}
	for _, list := range lists {
		if err = os.Rename(filepath.Join(staging, list.file), filepath.Join(dir, list.file)); err != nil {
			return fmt.Errorf("replace %s: %w", list.file, err)
		}
	}
	return nil
}

// services maps each display name to its resource name, services/{id}.
func (d *Downloader) services(ctx context.Context) (map[string]string, error) {
	names := map[string]string{}
	for token := ""; ; {
		var page servicesPage
		if err := d.get(
			ctx,
			d.billingURL+"/v1/services",
			pageQuery("pageSize", skuPageSize, token),
			&page,
		); err != nil {
			return nil, err
		}
		for _, service := range page.Services {
			names[service.DisplayName] = service.Name
		}
		if token = page.NextPageToken; token == "" {
			return names, nil
		}
	}
}

func (d *Downloader) skus(ctx context.Context, services map[string]string, service string) ([]json.RawMessage, error) {
	name, ok := services[service]
	if !ok {
		return nil, fmt.Errorf("google lists no service named %q", service)
	}
	var items []json.RawMessage
	for token := ""; ; {
		var page skusPage
		err := d.get(ctx, d.billingURL+"/v1/"+name+"/skus", pageQuery("pageSize", skuPageSize, token), &page)
		if err != nil {
			return nil, err
		}
		items = append(items, page.SKUs...)
		if token = page.NextPageToken; token == "" {
			return items, nil
		}
	}
}

// machineTypes asks zone by zone. The aggregated list covers every zone in one
// call, but on 2026-12-29 it left out about 500 of 38,633 entries without a
// warning, and different ones each time.
func (d *Downloader) machineTypes(ctx context.Context) ([]json.RawMessage, error) {
	zonesURL := d.computeURL + "/compute/v1/projects/" + url.PathEscape(d.login.Project) + "/zones"
	zones, err := d.computeList(ctx, zonesURL)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	perZone, failures := make([][]json.RawMessage, len(zones)), make([]error, len(zones))
	slots := make(chan struct{}, parallelZones)
	var group sync.WaitGroup
	for i, raw := range zones {
		var zone struct {
			Name string `json:"name"`
		}
		if err = json.Unmarshal(raw, &zone); err != nil {
			cancel()
			group.Wait()
			return nil, fmt.Errorf("decode zone: %w", err)
		}
		group.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			perZone[i], failures[i] = d.computeList(ctx, zonesURL+"/"+url.PathEscape(zone.Name)+"/machineTypes")
			if failures[i] != nil {
				cancel()
			}
		})
	}
	group.Wait()

	// The first failure cancels the others, so report the one that isn't a cancellation.
	for _, failure := range failures {
		if failure != nil && !errors.Is(failure, context.Canceled) {
			return nil, failure
		}
	}
	if err = errors.Join(failures...); err != nil {
		return nil, err
	}
	return slices.Concat(perZone...), nil
}

func (d *Downloader) computeList(ctx context.Context, address string) ([]json.RawMessage, error) {
	var items []json.RawMessage
	for token := ""; ; {
		var page computePage
		if err := d.get(ctx, address, pageQuery("maxResults", computePageSize, token), &page); err != nil {
			return nil, err
		}
		if page.Warning.Code != "" && page.Warning.Code != noResultsWarning {
			return nil, fmt.Errorf("GET %s: incomplete list: %s %s", address, page.Warning.Code, page.Warning.Message)
		}
		items = append(items, page.Items...)
		if token = page.NextPageToken; token == "" {
			return items, nil
		}
	}
}

func pageQuery(sizeName, size, token string) url.Values {
	query := url.Values{sizeName: {size}}
	if token != "" {
		query.Set("pageToken", token)
	}
	return query
}
