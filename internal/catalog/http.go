package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	requestTimeout = 2 * time.Minute
	maxRetries     = 3
	firstWait      = time.Second
)

// temporaryError marks a failure that may pass if the request is sent again.
type temporaryError struct{ error }

func (e temporaryError) Unwrap() error { return e.error }

// get fetches one page into out, and retries a temporary failure.
func (d *Downloader) get(ctx context.Context, address string, query url.Values, out any) error {
	pause := firstWait
	for retry := 0; ; retry++ {
		err := d.getOnce(ctx, address, query, out)
		_, temporary := errors.AsType[temporaryError](err)
		if !temporary || retry == maxRetries || ctx.Err() != nil {
			return err
		}
		d.logger.Warn().Err(err).Dur("wait", pause).Msg("download failed, trying again")
		if waitErr := d.wait(ctx, pause); waitErr != nil {
			return errors.Join(err, waitErr)
		}
		pause *= 2
	}
}

func (d *Downloader) getOnce(ctx context.Context, address string, query url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"?"+query.Encode(), nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	// The token goes in a header, because Go puts the address in its errors.
	req.Header.Set("Authorization", "Bearer "+d.login.Token)

	resp, err := d.http.Do(req)
	if err != nil {
		return temporaryError{err}
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return temporaryError{fmt.Errorf("read %s: %w", address, err)}
	}
	if resp.StatusCode != http.StatusOK {
		return statusError(address, resp.StatusCode, body)
	}
	if err = json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode %s: %w", address, err)
	}
	return nil
}

func statusError(address string, code int, body []byte) error {
	var reply struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	message := http.StatusText(code)
	if json.Unmarshal(body, &reply) == nil && reply.Error.Message != "" {
		message = reply.Error.Message
	}
	err := fmt.Errorf("GET %s: HTTP %d: %s", address, code, message)
	switch code {
	case http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway,
		http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return temporaryError{err}
	default:
		return err
	}
}

func sleep(ctx context.Context, pause time.Duration) error {
	timer := time.NewTimer(pause)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
