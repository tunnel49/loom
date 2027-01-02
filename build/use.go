package build

import (
	"context"
	"io"
	"log/slog"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/log"
)

// dial connects to the namespace that the environment names.
func dial(ctx context.Context, getenv func(string) string, problems io.Writer) (client.Client, error) {
	options := client.Options{
		HostPort:  getenv("TEMPORAL_ADDRESS"),
		Namespace: getenv("TEMPORAL_NAMESPACE"),
		Logger:    log.NewStructuredLogger(slog.New(slog.NewTextHandler(problems, &slog.HandlerOptions{Level: slog.LevelWarn}))),
	}
	if key := getenv("TEMPORAL_API_KEY"); key != "" { // Temporal's local server takes none
		options.Credentials = client.NewAPIKeyStaticCredentials(key)
	}
	return client.DialContext(ctx, options)
}
