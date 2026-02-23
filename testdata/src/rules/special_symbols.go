package a

import "log/slog"

func TestSpecialSymbols() {
	slog.Info("server started!")  // want "log message must not contain special characters or emoji"
	slog.Info("server started 🚀") // want "log message must not contain special characters or emoji"
	slog.Info("server started")   // OK
	slog.Info("hello 123")        // OK
	slog.Info("a\tb")             // want "log message must not contain special characters or emoji"
}
