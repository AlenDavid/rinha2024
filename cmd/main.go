package cmd

import (
	"context"
	"log/slog"

	"github.com/alendavid/rinha2024/internal/server"
)

func Execute() error {
	ctx := context.Background()

	slog.InfoContext(ctx, "starting app")

	return server.New().Listen(ctx)
}
