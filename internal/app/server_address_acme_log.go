package app

import (
	"fmt"
	"slices"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"go.uber.org/zap/zapcore"
)

// acmeLogCore hands certmagic's warnings and errors (server_address_acme.go)
// to the server's own log, with their fields; what it says below that stays
// unwritten.
type acmeLogCore struct {
	app    core.App
	fields []zapcore.Field
}

func (log *acmeLogCore) Enabled(level zapcore.Level) bool { return level >= zapcore.WarnLevel }

func (log *acmeLogCore) With(fields []zapcore.Field) zapcore.Core {
	return &acmeLogCore{app: log.app, fields: append(slices.Clone(log.fields), fields...)}
}

func (log *acmeLogCore) Check(entry zapcore.Entry, checked *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if log.Enabled(entry.Level) {
		return checked.AddCore(entry, log)
	}
	return checked
}

func (log *acmeLogCore) Write(entry zapcore.Entry, fields []zapcore.Field) error {
	encoder := zapcore.NewMapObjectEncoder()
	for _, field := range append(slices.Clone(log.fields), fields...) {
		field.AddTo(encoder)
	}
	keys := make([]string, 0, len(encoder.Fields))
	for key := range encoder.Fields {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	args := make([]any, 0, 2*len(keys))
	for _, key := range keys {
		args = append(args, key, acmeLogValue(encoder.Fields[key]))
	}
	if entry.Level >= zapcore.ErrorLevel {
		log.app.Logger().Error("address certificate: "+entry.Message, args...)
	} else {
		log.app.Logger().Warn("address certificate: "+entry.Message, args...)
	}
	return nil
}

func (log *acmeLogCore) Sync() error { return nil }

// acmeLogValue is a field as the server's log writes it: durations, times
// and anything else not plain JSON as text.
func acmeLogValue(value any) any {
	switch value := value.(type) {
	case string, bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return value
	case time.Duration:
		return value.String()
	case time.Time:
		return value.Format(time.RFC3339)
	case fmt.Stringer:
		return value.String()
	}
	return fmt.Sprint(value)
}
