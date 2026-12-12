// Package monitoriozap records zap log entries as Monitor.io breadcrumbs and,
// optionally, events.
package monitoriozap

import (
	"reflect"
	"time"

	"go.uber.org/zap/zapcore"

	monitorio "github.com/monitor-io/monitorio-go/v2"
)

// Options configures NewCore.
type Options struct {
	// BreadcrumbLevel is the lowest level recorded as a breadcrumb. It
	// defaults to zapcore.InfoLevel.
	BreadcrumbLevel *zapcore.Level
	// EventLevel is the lowest level also sent as an event: an exception
	// event when the entry has an error field, else a message event. Nil,
	// the default, sends no events.
	EventLevel *zapcore.Level
}

// NewCore returns a zapcore.Core that records entries on
// monitorio.CurrentScope. Tee it with the core that writes your logs:
//
//	logger := zap.New(zapcore.NewTee(core, monitoriozap.NewCore(monitoriozap.Options{})))
func NewCore(opts Options) zapcore.Core {
	c := &core{breadcrumbs: zapcore.InfoLevel, events: opts.EventLevel}
	if opts.BreadcrumbLevel != nil {
		c.breadcrumbs = *opts.BreadcrumbLevel
	}
	return c
}

type core struct {
	breadcrumbs zapcore.Level
	events      *zapcore.Level
	fields      []zapcore.Field
}

func (c *core) Enabled(level zapcore.Level) bool {
	return level >= c.breadcrumbs || (c.events != nil && level >= *c.events)
}

func (c *core) With(fields []zapcore.Field) zapcore.Core {
	clone := *c
	clone.fields = append(append([]zapcore.Field(nil), c.fields...), fields...)
	return &clone
}

func (c *core) Check(entry zapcore.Entry, checked *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(entry.Level) {
		return checked.AddCore(entry, c)
	}
	return checked
}

// Write records entry. It never panics: a field that panics while it is
// encoded must not crash the application through this core.
func (c *core) Write(entry zapcore.Entry, fields []zapcore.Field) error {
	defer func() { _ = recover() }()
	enc := zapcore.NewMapObjectEncoder()
	var err error
	for _, list := range [][]zapcore.Field{c.fields, fields} {
		for _, f := range list {
			if f.Type == zapcore.ErrorType {
				if e, ok := f.Interface.(error); ok && !isNilPointer(e) && (err == nil || f.Key == "error") {
					err = e
				}
			}
			f.AddTo(enc)
		}
	}
	level := monitorioLevel(entry.Level)
	if entry.Level >= c.breadcrumbs {
		defer monitorio.AddBreadcrumb(monitorio.Breadcrumb{
			Type: "default", Category: "log", Message: entry.Message,
			Level: level, Data: enc.Fields, Timestamp: entry.Time,
		})
	}
	if c.events == nil || entry.Level < *c.events {
		return nil
	}
	opts := []monitorio.CaptureOption{monitorio.WithLevel(level), monitorio.WithExtra(enc.Fields), monitorio.WithLogRecord()}
	if err != nil {
		monitorio.CaptureException(err, opts...)
	} else {
		monitorio.CaptureMessage(entry.Message, opts...)
	}
	if entry.Level >= zapcore.DPanicLevel {
		monitorio.Flush(2 * time.Second)
	}
	return nil
}

// isNilPointer reports whether err holds a nil pointer. zap encodes such a
// field as "<nil>"; it is no error to report.
func isNilPointer(err error) bool {
	v := reflect.ValueOf(err)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

func (c *core) Sync() error {
	monitorio.Flush(2 * time.Second)
	return nil
}

func monitorioLevel(level zapcore.Level) monitorio.Level {
	switch {
	case level >= zapcore.DPanicLevel:
		return monitorio.LevelFatal
	case level >= zapcore.ErrorLevel:
		return monitorio.LevelError
	case level >= zapcore.WarnLevel:
		return monitorio.LevelWarning
	case level >= zapcore.InfoLevel:
		return monitorio.LevelInfo
	}
	return monitorio.LevelDebug
}
