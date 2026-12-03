// Package logger is a logger that embeds *slog.Logger, as utils_go's error_logger does: its Info,
// Warn, With and the other promoted methods are slog's, and its Error takes an error.
package logger

import (
	"context"
	"fmt"
	"log/slog"
)

type Logger struct {
	*slog.Logger
}

// Error logs the error as an object, with the input added to the error rather than to the line.
func (logger *Logger) Error(message string, err error, input ...any) {
	logger.Logger.Error(message, slog.Group("error", slog.String("message", err.Error())), slog.Int("inputs", len(input)))
}

// LogError logs the error with the arguments, which it forwards to slog, as utils_go's log/error does.
func LogError(message string, err error, logger *slog.Logger, args ...any) { // want LogError:"forwards keys and values to slog"
	logger.ErrorContext(context.WithValue(context.Background(), errorKey{}, err), message, args...)
}

type errorKey struct{}

// Attrs forwards attributes.
func (logger *Logger) Attrs(message string, attrs ...slog.Attr) { // want Attrs:"forwards attributes to slog"
	logger.LogAttrs(context.Background(), slog.LevelWarn, message, attrs...)
}

// Appended keeps the caller's arguments first, where they pair as given.
func Appended(message string, args ...any) { // want Appended:"forwards keys and values to slog"
	args = append(args, "count", 1)
	slog.Info(message, args...)
}

// Chain forwards through Later, declared after it.
func Chain(message string, args ...any) { // want Chain:"forwards keys and values to slog"
	Later(message, args...)
}

func Later(message string, args ...any) { // want Later:"forwards keys and values to slog"
	slog.Warn(message, args...)
}

// Grouped writes the arguments within a group.
func Grouped(message string, args ...any) {
	slog.Info(message, slog.Group("upload", args...))
}

// Prepended shifts the caller's arguments.
func Prepended(message string, args ...any) {
	args = append([]any{"count"}, args...)
	slog.Info(message, args...)
}

// GroupedLogger logs within a group.
func GroupedLogger(logger *slog.Logger, message string, args ...any) {
	logger.WithGroup("upload").Info(message, args...)
}

// Formatted is not a logging call.
func Formatted(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

// Values is variadic in neither of the kinds slog takes.
func Values(message string, values ...slog.Value) {
	slog.Info(message, "count", len(values))
}

// OtherSlice spreads a slice of its own, not its arguments.
func OtherSlice(message string, args ...any) {
	local := []any{"count", len(args)}
	slog.Info(message, local...)
}

// NewGrouped returns a grouped logger.
func NewGrouped() *slog.Logger { // want NewGrouped:"returns a grouped logger"
	return slog.Default().WithGroup("upload")
}

// Positional logs each argument under a key of its position.
func Positional(message string, args ...any) {
	for index, value := range args {
		args[index] = slog.Any(fmt.Sprintf("arg%d", index), value)
	}

	slog.Info(message, args...)
}

func sanitize([]any) {}

// Sanitized has its arguments changed by another function.
func Sanitized(message string, args ...any) {
	sanitize(args)
	slog.Info(message, args...)
}

// Copied has its arguments overwritten.
func Copied(message string, args ...any) {
	copy(args, []any{"count", 1})
	slog.Info(message, args...)
}

// Addressed has an argument written through its address.
func Addressed(message string, args ...any) {
	if len(args) > 0 {
		first := &args[0]
		*first = "name"
	}

	slog.Info(message, args...)
}

func scrub(args ...any) {
	if len(args) > 0 {
		args[0] = "name"
	}
}

// Scrubbed spreads its arguments into a function that changes them.
func Scrubbed(message string, args ...any) {
	scrub(args...)
	slog.Info(message, args...)
}

// Default is a logger of the package's, which another may give a grouped one.
var Default = slog.Default()

// Service logs within a group of its own.
type Service struct {
	*slog.Logger // want Logger:"holds a grouped logger"
}

func NewService() *Service {
	return &Service{Logger: slog.Default().WithGroup("service")}
}

// KeyValues forwards keys and values.
func (logger *Logger) KeyValues(message string, args ...any) { // want KeyValues:"forwards keys and values to slog"
	logger.Info(message, args...)
}
