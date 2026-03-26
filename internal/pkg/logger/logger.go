package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var Logger zerolog.Logger
var consoleColorsEnabled bool

// InitLogger initializes the zerolog logger
func InitLogger(environment string) {
	zerolog.TimeFieldFormat = time.RFC3339

	var output io.Writer = os.Stdout

	// Pretty logging for development
	if environment == "development" || environment == "dev" {
		consoleColorsEnabled = true
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: "15:04:05",
			NoColor:    false,
		}
	} else {
		consoleColorsEnabled = false
	}

	// Set log level based on environment
	var level zerolog.Level
	switch environment {
	case "production", "prod":
		level = zerolog.InfoLevel
	case "development", "dev":
		level = zerolog.DebugLevel
	case "test":
		level = zerolog.WarnLevel
	default:
		level = zerolog.InfoLevel
	}

	Logger = zerolog.New(output).
		Level(level).
		With().
		Timestamp().
		Caller().
		Logger()

	log.Logger = Logger
}

// GetLogger returns the logger instance
func GetLogger() zerolog.Logger {
	return Logger
}

// ConsoleColorsEnabled reports whether pretty console logs with colors are enabled.
func ConsoleColorsEnabled() bool {
	return consoleColorsEnabled
}

// Info logs an info message
func Info(message string) {
	Logger.Info().Msg(message)
}

// Debug logs a debug message
func Debug(message string) {
	Logger.Debug().Msg(message)
}

// Warn logs a warning message
func Warn(message string) {
	Logger.Warn().Msg(message)
}

// Error logs an error message
func Error(err error, message string) {
	Logger.Error().Err(err).Msg(message)
}

// Fatal logs a fatal message and exits
func Fatal(err error, message string) {
	Logger.Fatal().Err(err).Msg(message)
}
