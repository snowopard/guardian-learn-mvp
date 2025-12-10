package utils

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

type Logger struct {
	logger zerolog.Logger
}

func NewLogger(level string, output io.Writer) *Logger {
	// Parse log level
	logLevel, err := zerolog.ParseLevel(level)
	if err != nil {
		logLevel = zerolog.InfoLevel
	}

	// Create logger
	zerolog.SetGlobalLevel(logLevel)
	zerolog.TimeFieldFormat = time.RFC3339Nano

	logger := zerolog.New(output).
		With().
		Timestamp().
		Logger()

	return &Logger{logger: logger}
}

func (l *Logger) Debug(msg string, fields ...interface{}) {
	l.logger.Debug().Fields(fields).Msg(msg)
}

func (l *Logger) Info(msg string, fields ...interface{}) {
	l.logger.Info().Fields(fields).Msg(msg)
}

func (l *Logger) Warn(msg string, fields ...interface{}) {
	l.logger.Warn().Fields(fields).Msg(msg)
}

func (l *Logger) Error(msg string, fields ...interface{}) {
	l.logger.Error().Fields(fields).Msg(msg)
}

func (l *Logger) Fatal(msg string, fields ...interface{}) {
	l.logger.Fatal().Fields(fields).Msg(msg)
}

func (l *Logger) With(fields map[string]interface{}) *Logger {
	return &Logger{
		logger: l.logger.With().Fields(fields).Logger(),
	}
}

// Structured logging helpers
func (l *Logger) LogRequest(method, path, ip string, duration time.Duration, status int) {
	l.Info("HTTP Request",
		"method", method,
		"path", path,
		"ip", ip,
		"duration_ms", duration.Milliseconds(),
		"status", status,
	)
}

func (l *Logger) LogQuery(userID, entity, sqlHash string, duration time.Duration, rows int, success bool) {
	l.Info("Query Execution",
		"user_id", userID,
		"entity", entity,
		"sql_hash", sqlHash,
		"duration_ms", duration.Milliseconds(),
		"rows_affected", rows,
		"success", success,
	)
}

func (l *Logger) LogAuditEvent(eventID, userID, action, entity string, success bool) {
	l.Info("Audit Event",
		"event_id", eventID,
		"user_id", userID,
		"action", action,
		"entity", entity,
		"success", success,
	)
}

func (l *Logger) LogSecurityEvent(event, userID, resource string, severity string) {
	l.Warn("Security Event",
		"event", event,
		"user_id", userID,
		"resource", resource,
		"severity", severity,
	)
}

func (l *Logger) LogSystemEvent(component, event string, data interface{}) {
	l.Info("System Event",
		"component", component,
		"event", event,
		"data", data,
	)
}

// Global logger instance
var globalLogger *Logger

func InitGlobalLogger(level, format, output string) {
	var writer io.Writer = os.Stdout

	if output == "file" {
		file, err := os.OpenFile("logs/agentic-gateway.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			panic(err)
		}
		writer = io.MultiWriter(os.Stdout, file)
	}

	if format == "json" {
		// JSON format is default for zerolog
		globalLogger = NewLogger(level, writer)
	} else {
		// Console format
		consoleWriter := zerolog.ConsoleWriter{
			Out:        writer,
			TimeFormat: time.RFC3339,
		}
		globalLogger = NewLogger(level, consoleWriter)
	}
}

func GetLogger() *Logger {
	if globalLogger == nil {
		InitGlobalLogger("info", "json", "stdout")
	}
	return globalLogger
}
