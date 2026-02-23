package a

import (
	"fmt"
	"log/slog"
)

func TestSensitiveMessage() {
	slog.Info("user password is secret")         // want "log message may contain sensitive data"
	slog.Info("token expired")                   // want "log message may contain sensitive data"
	slog.Info("api_key=12345")                   // want "log message may contain sensitive data" "log message must not contain special characters or emoji"
	slog.Info("user authenticated successfully") // OK
}

func TestFields() {
	slog.Info("message", "token", "abc")                 // want "slog field may contain sensitive data"
	slog.Info("message", slog.String("password", "123")) // want "slog field may contain sensitive data"
	slog.Info("message", "api_key", "secret")            // want "slog field may contain sensitive data"
	slog.Info("message", "user_id", 123)                 // OK
}

func TestSprintf() {
	secret := "mypass"
	slog.Info(fmt.Sprintf("user password: %s", secret)) // want "log message may contain sensitive data" "log message must not contain special characters or emoji"
}
