package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/rs/zerolog/pkgerrors"
	"gopkg.in/natefinch/lumberjack.v2"
)

type Config struct {
	Level      string
	File       string
	WailsFile  string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   int
	Console    int
}

func Init(cfg Config) {
	zerolog.TimeFieldFormat = time.RFC3339
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack

	var writers []io.Writer

	if cfg.File != "" {
		lj := &lumberjack.Logger{
			Filename:   cfg.File,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress != 0,
		}
		lumberjackFile = lj
		writers = append(writers, lj)
	}

	if cfg.Console != 0 {
		writers = append(writers, zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: time.RFC3339,
		})
	}

	if len(writers) == 0 {
		writers = append(writers, zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: time.RFC3339,
		})
	}

	var writer io.Writer
	if len(writers) == 1 {
		writer = writers[0]
	} else {
		writer = io.MultiWriter(writers...)
	}

	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		level = zerolog.DebugLevel
	}

	zerolog.SetGlobalLevel(level)
	log.Logger = zerolog.New(writer).With().Timestamp().Caller().Logger()

	// Separate logger for Wails internal logs.
	if cfg.WailsFile != "" && cfg.WailsFile != cfg.File {
		wailsLj := &lumberjack.Logger{
			Filename:   cfg.WailsFile,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress != 0,
		}
		wailsLumberjackFile = wailsLj
		wZlog := zerolog.New(wailsLj).With().Timestamp().Logger()
		wailsLogger = &wZlog
	}
}

var lumberjackFile io.Closer
var wailsLumberjackFile io.Closer
var wailsLogger *zerolog.Logger

func Sync() {
	if lumberjackFile != nil {
		lumberjackFile.Close()
	}
	if wailsLumberjackFile != nil {
		wailsLumberjackFile.Close()
	}
}

func Debug() *zerolog.Event { return log.Debug() }
func Info() *zerolog.Event  { return log.Info() }
func Warn() *zerolog.Event  { return log.Warn() }
func Error() *zerolog.Event { return log.Error() }
func Fatal() *zerolog.Event { return log.Fatal() }
func Panic() *zerolog.Event { return log.Panic() }

func SetLevel(level string) error {
	l, err := zerolog.ParseLevel(level)
	if err != nil {
		return err
	}
	zerolog.SetGlobalLevel(l)
	return nil
}

// --- slog → zerolog bridge ---

type wailsSlogHandler struct {
	logger *zerolog.Logger
	attrs  []slog.Attr
}

func NewSlogHandler() slog.Handler {
	l := &log.Logger
	if wailsLogger != nil {
		l = wailsLogger
	}
	return &wailsSlogHandler{logger: l}
}

func (h *wailsSlogHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= slog.LevelDebug
}

func (h *wailsSlogHandler) Handle(_ context.Context, r slog.Record) error {
	evt := levelToZerolog(h.logger, r.Level)
	if evt == nil {
		return nil
	}
	r.Attrs(func(a slog.Attr) bool {
		if a.Equal(slog.Attr{}) {
			return true
		}
		evt = addSlogAttr(evt, a)
		return true
	})
	for _, a := range h.attrs {
		evt = addSlogAttr(evt, a)
	}
	evt.Msg(r.Message)
	return nil
}

func (h *wailsSlogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	cp := make([]slog.Attr, len(h.attrs), len(h.attrs)+len(attrs))
	copy(cp, h.attrs)
	cp = append(cp, attrs...)
	return &wailsSlogHandler{logger: h.logger, attrs: cp}
}

func (h *wailsSlogHandler) WithGroup(name string) slog.Handler { return h }

func levelToZerolog(logger *zerolog.Logger, level slog.Level) *zerolog.Event {
	switch {
	case level < slog.LevelInfo:
		return logger.Debug()
	case level < slog.LevelWarn:
		return logger.Info()
	case level < slog.LevelError:
		return logger.Warn()
	default:
		return logger.Error()
	}
}

func addSlogAttr(evt *zerolog.Event, a slog.Attr) *zerolog.Event {
	switch a.Value.Kind() {
	case slog.KindString:
		return evt.Str(a.Key, a.Value.String())
	case slog.KindInt64:
		return evt.Int64(a.Key, a.Value.Int64())
	case slog.KindUint64:
		return evt.Uint64(a.Key, a.Value.Uint64())
	case slog.KindFloat64:
		return evt.Float64(a.Key, a.Value.Float64())
	case slog.KindBool:
		return evt.Bool(a.Key, a.Value.Bool())
	case slog.KindDuration:
		return evt.Dur(a.Key, a.Value.Duration())
	case slog.KindTime:
		return evt.Time(a.Key, a.Value.Time())
	default:
		return evt.Any(a.Key, a.Value.Any())
	}
}
