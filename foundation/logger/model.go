package logger

import (
	"context"
	"log/slog"
	"time"
)

// =================================================================
// Record represents the data that is being logged.
type Record struct {
	Time    time.Time
	Message string
	Level   Level
	Attrs   map[string]any
}

func toRecord(r slog.Record) Record {
	atts := make(map[string]any, r.NumAttrs())

	// Convert slog.Attr to map[string]any
	f := func(attr slog.Attr) bool {
		atts[attr.Key] = attr.Value.Any()
		return true
	}
	// Iterate over attributes and populate the map
	r.Attrs(f)

	return Record{
		Time:    r.Time,
		Message: r.Message,
		Level:   Level(r.Level),
		Attrs:   atts,
	}
}

// =================================================================
// EventFn defines a function type that processes a log [Record] within a given context.
type EventFn func(ctx context.Context, r Record)

// Events holds optional event functions for different log levels.
type Events struct {
	Debug EventFn
	Info  EventFn
	Warn  EventFn
	Error EventFn
}
