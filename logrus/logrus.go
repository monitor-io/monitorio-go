// Package monitoriologrus records logrus entries as Monitor.io breadcrumbs and,
// optionally, events.
package monitoriologrus

import (
	"fmt"
	"reflect"
	"time"

	"github.com/sirupsen/logrus"

	monitorio "github.com/monitor-io/monitorio-go/v2"
)

// Options configures NewHook.
type Options struct {
	// BreadcrumbLevel is the most verbose level recorded as a breadcrumb. It
	// defaults to logrus.InfoLevel.
	BreadcrumbLevel *logrus.Level
	// EventLevel is the most verbose level also sent as an event: an
	// exception event when the entry has an error field, else a message
	// event. Nil, the default, sends no events.
	EventLevel *logrus.Level
}

// Hook is a logrus.Hook. Entries logged WithContext use the scope on the
// context, such as a request's scope; others use monitorio.CurrentScope.
//
//	logrus.AddHook(monitoriologrus.NewHook(monitoriologrus.Options{}))
type Hook struct {
	breadcrumbs logrus.Level
	events      *logrus.Level
}

// NewHook returns a Hook configured by opts.
func NewHook(opts Options) *Hook {
	h := &Hook{breadcrumbs: logrus.InfoLevel, events: opts.EventLevel}
	if opts.BreadcrumbLevel != nil {
		h.breadcrumbs = *opts.BreadcrumbLevel
	}
	return h
}

// Levels returns the levels the hook records.
func (h *Hook) Levels() []logrus.Level {
	most := h.breadcrumbs
	if h.events != nil && *h.events > most {
		most = *h.events
	}
	var out []logrus.Level
	for _, level := range logrus.AllLevels {
		if level <= most {
			out = append(out, level)
		}
	}
	return out
}

// Fire records entry. It never panics: a hook that did would turn a log
// call into a crash of the application.
func (h *Hook) Fire(entry *logrus.Entry) error {
	defer func() { _ = recover() }()
	data := make(map[string]any, len(entry.Data))
	var err error
	for key, value := range entry.Data {
		if e, ok := value.(error); ok {
			text, isNil := errorText(e)
			if !isNil && (key == logrus.ErrorKey || err == nil) {
				err = e
			}
			value = text
		}
		data[key] = value
	}
	level := monitorioLevel(entry.Level)
	var scope *monitorio.Scope
	if entry.Context != nil {
		scope = monitorio.ScopeFromContext(entry.Context)
	}
	if scope == nil {
		scope = monitorio.CurrentScope()
	}
	if entry.Level <= h.breadcrumbs {
		defer scope.AddBreadcrumb(monitorio.Breadcrumb{
			Type: "default", Category: "log", Message: entry.Message,
			Level: level, Data: data, Timestamp: entry.Time,
		})
	}
	if h.events == nil || entry.Level > *h.events {
		return nil
	}
	opts := []monitorio.CaptureOption{monitorio.WithLevel(level), monitorio.WithExtra(data), monitorio.WithLogRecord()}
	if entry.Context != nil {
		opts = append(opts, monitorio.WithContext(entry.Context))
	}
	if err != nil {
		monitorio.CaptureException(err, opts...)
	} else {
		monitorio.CaptureMessage(entry.Message, opts...)
	}
	if entry.Level <= logrus.FatalLevel {
		monitorio.Flush(2 * time.Second)
	}
	return nil
}

// errorText is err.Error() for the breadcrumb and the extra data. A nil
// pointer in the interface, whose Error method would dereference it, gives
// "<nil>" as logrus prints it, and isNil: it is no error to report. An Error
// method that panics gives a placeholder.
func errorText(err error) (text string, isNil bool) {
	if v := reflect.ValueOf(err); v.Kind() == reflect.Pointer && v.IsNil() {
		return "<nil>", true
	}
	defer func() {
		if recover() != nil {
			text = fmt.Sprintf("<unprintable %T>", err)
		}
	}()
	return err.Error(), false
}

func monitorioLevel(level logrus.Level) monitorio.Level {
	switch level {
	case logrus.PanicLevel, logrus.FatalLevel:
		return monitorio.LevelFatal
	case logrus.ErrorLevel:
		return monitorio.LevelError
	case logrus.WarnLevel:
		return monitorio.LevelWarning
	case logrus.InfoLevel:
		return monitorio.LevelInfo
	}
	return monitorio.LevelDebug
}
