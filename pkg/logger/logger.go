package logger

import (
	"os"
	"strings"

	"github.com/rs/zerolog"
)

// Interface defines the logging operations used by the application.
type Interface interface {
	// Debug writes a debug-level log entry.
	Debug(message any, args ...any)

	// Info writes an info-level log entry.
	Info(message string, args ...any)

	// Warn writes a warning-level log entry.
	Warn(message string, args ...any)

	// Error writes an error-level log entry.
	Error(message any, args ...any)

	// Fatal writes a fatal-level log entry and terminates the process.
	Fatal(message any, args ...any)
}

// Logger implements Interface using zerolog.
type Logger struct {
	logger *zerolog.Logger
}

var _ Interface = (*Logger)(nil)

// New creates a Logger configured with the given log level.
func New(level string) *Logger {
	var l zerolog.Level

	switch strings.ToLower(level) {
	case "error":
		l = zerolog.ErrorLevel
	case "warn":
		l = zerolog.WarnLevel
	case "info":
		l = zerolog.InfoLevel
	case "debug":
		l = zerolog.DebugLevel
	default:
		l = zerolog.InfoLevel
	}

	zerolog.SetGlobalLevel(l)

	skipFrameCount := 3
	logger := zerolog.New(os.Stdout).With().Timestamp().CallerWithSkipFrameCount(zerolog.CallerSkipFrameCount + skipFrameCount).Logger()

	return &Logger{
		logger: new(logger),
	}
}

// Debug writes a debug-level log entry.
func (l *Logger) Debug(message any, args ...any) {
	l.msg(zerolog.DebugLevel, message, args...)
}

// Info writes an info-level log entry.
func (l *Logger) Info(message string, args ...any) {
	l.log(zerolog.InfoLevel, message, args...)
}

// Warn writes a warning-level log entry.
func (l *Logger) Warn(message string, args ...any) {
	l.log(zerolog.WarnLevel, message, args...)
}

// Error writes an error-level log entry.
func (l *Logger) Error(message any, args ...any) {
	l.msg(zerolog.ErrorLevel, message, args...)
}

// Fatal writes a fatal-level log entry and terminates the process.
func (l *Logger) Fatal(message any, args ...any) {
	l.msg(zerolog.FatalLevel, message, args...)

	os.Exit(1)
}

func (l *Logger) log(level zerolog.Level, message string, args ...any) {
	if len(args) == 0 {
		l.logger.WithLevel(level).Msg(message)

		return
	}

	l.logger.WithLevel(level).Msgf(message, args...)
}

func (l *Logger) msg(level zerolog.Level, message any, args ...any) {
	switch msg := message.(type) {
	case error:
		event := l.logger.WithLevel(level).Err(msg)

		if len(args) == 0 {
			event.Msg(msg.Error())

			return
		}

		format, ok := args[0].(string)
		if !ok {
			event.Msg(msg.Error())

			return
		}

		if len(args) == 1 {
			event.Msg(format)

			return
		}

		event.Msgf(format, args[1:]...)

	case string:
		l.log(level, msg, args...)

	default:
		l.log(level, "%s message %v has unknown type %T", level, message, message)
	}
}
