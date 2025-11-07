package logger

import "log/slog"

// Level represents the severity level of a log message.
type Level slog.Level

// Predefined log levels.
const (
	LevelDebug Level = Level(slog.LevelDebug)
	LevelInfo  Level = Level(slog.LevelInfo)
	LevelWarn  Level = Level(slog.LevelWarn)
	LevelError Level = Level(slog.LevelError)
)
