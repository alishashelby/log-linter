package a

import "log/slog"

func TestEnglish() {
	slog.Info("привет мир")  // want "log message must be in english only"
	slog.Info("hello world") // OK
	slog.Info("hello 世界")    // want "log message must be in english only"
}
