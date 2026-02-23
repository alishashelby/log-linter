package a

import (
	"context"
	"log/slog"
)

func TestLowercase() {
	slog.Info("Server started") // want "log message must start with a lowercase letter"
	slog.Info("server started") // OK

	slog.InfoContext(context.Background(), "Hello")              // want "log message must start with a lowercase letter"
	slog.Log(context.Background(), slog.LevelInfo, "Hello")      // want "log message must start with a lowercase letter"
	slog.LogAttrs(context.Background(), slog.LevelInfo, "Hello") // want "log message must start with a lowercase letter"
}
