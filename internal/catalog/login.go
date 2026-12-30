package catalog

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Login is a short-lived Google access token and the project that lists the
// machine types. Never log it.
type Login struct {
	Token   string
	Project string
}

// GcloudLogin asks the gcloud command for the current user's login.
func GcloudLogin(ctx context.Context) (Login, error) {
	token, err := gcloud(ctx, "auth", "print-access-token")
	if err != nil {
		return Login{}, fmt.Errorf("get a Google login, try `gcloud auth login`: %w", err)
	}
	project, err := gcloud(ctx, "config", "get-value", "project")
	if err != nil {
		return Login{}, fmt.Errorf("get the project, try `gcloud config set project PROJECT_ID`: %w", err)
	}
	return Login{Token: token, Project: project}, nil
}

func gcloud(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "gcloud", args...).Output()
	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New("gcloud is not installed, see https://cloud.google.com/sdk/docs/install")
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return "", fmt.Errorf("gcloud: %w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
	}
	if err != nil {
		return "", fmt.Errorf("run gcloud: %w", err)
	}
	value := strings.TrimSpace(string(out))
	if value == "" {
		return "", errors.New("gcloud returned nothing")
	}
	return value, nil
}
