// Package logger initialises a global zerolog logger with lumberjack log
// rotation and re-exports the most common zerolog convenience functions so
// callers can write logger.Info().Msg("...") without importing zerolog directly.
//
// Usage:
//
//	logger.Init(logger.Config{Level: "debug", Console: true})
//	defer logger.Sync()
//
//	logger.Info().Str("key", "val").Msg("hello")
//	logger.Error().Err(err).Msg("something went wrong")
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

// Config defines the logger behaviour. Defaults are suitable for development.
type Config struct {
	Level      string `yaml:"level"`       // debug, info, warn, error, fatal, panic
	File       string `yaml:"file"`        // business log file (empty = disable file logging)
	WailsFile  string `yaml:"wails_file"`  // Wails internal log file; empty = share business log
	MaxSize    int    `yaml:"max_size"`    // megabytes before rotation (default 10)
	MaxBackups int    `yaml:"max_backups"` // number of old files to keep (default 5)
	MaxAge     int    `yaml:"max_age"`     // days to keep old files (default 30)
	Compress   bool   `yaml:"compress"`    // gzip rotated files
	Console    bool   `yaml:"console"`     // also write to stderr with colour
}

// Init configures the global zerolog logger. Pass a zero-value Config to use
// defaults. After Init, use zerolog.L / log.Info().Msg(...) throughout the app.
func Init(cfg Config) {

	zerolog.TimeFieldFormat = time.RFC3339
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack

	var writers []io.Writer

	// File writer with rotation
	if cfg.File != "" {
		lj := &lumberjack.Logger{
			Filename:   cfg.File,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
		}
		lumberjackFile = lj
		writers = append(writers, lj)
	}

	// Console writer (colourised, human-readable)
	if cfg.Console {
		writers = append(writers, zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: time.RFC3339,
		})
	}

	// Fallback: at least console output
	if len(writers) == 0 {
		writers = append(writers, zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: time.RFC3339,
		})
	}

	// Combine writers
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
	log.Logger = zerolog.New(writer).
		With().
		Timestamp().
		Caller().
		Logger()

	// If WailsFile is set and different from main File, create a separate
	// logger for Wails internal logs.
	if cfg.WailsFile != "" && cfg.WailsFile != cfg.File {
		wailsLj := &lumberjack.Logger{
			Filename:   cfg.WailsFile,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
		}
		wailsLumberjackFile = wailsLj
		wZlog := zerolog.New(wailsLj).
			With().
			Timestamp().
			Logger()
		wailsLogger = &wZlog
	}
}

// lumberjackFile holds a reference to the main rotation logger so Sync()
// can close it cleanly on shutdown.
var lumberjackFile io.Closer

// wailsLumberjackFile holds a reference to the Wails-specific logger.
var wailsLumberjackFile io.Closer

// wailsLogger is a separate zerolog.Logger for Wails internal logs.
// When non-nil, NewSlogHandler uses it instead of the global logger.
var wailsLogger *zerolog.Logger

// ---------------------------------------------------------------------------
// Convenience re-exports of the most common zerolog package-level functions.
// ---------------------------------------------------------------------------

// Sync closes all underlying lumberjack log files. Defer after Init() when
// file logging is enabled.
func Sync() {
	if lumberjackFile != nil {
		lumberjackFile.Close()
	}
	if wailsLumberjackFile != nil {
		wailsLumberjackFile.Close()
	}
}

// Debug starts a debug-level log event on the global logger.
func Debug() *zerolog.Event { return log.Debug() }

// Info starts an info-level log event on the global logger.
func Info() *zerolog.Event { return log.Info() }

// Warn starts a warning-level log event on the global logger.
func Warn() *zerolog.Event { return log.Warn() }

// Error starts an error-level log event on the global logger.
func Error() *zerolog.Event { return log.Error() }

// Fatal starts a fatal-level log event on the global logger, then exits.
func Fatal() *zerolog.Event { return log.Fatal() }

// Panic starts a panic-level log event on the global logger, then panics.
func Panic() *zerolog.Event { return log.Panic() }

// SetLevel sets the global log level.
func SetLevel(level string) error {
	l, err := zerolog.ParseLevel(level)
	if err != nil {
		return err
	}
	zerolog.SetGlobalLevel(l)
	return nil
}

// ---------------------------------------------------------------------------
// slog → zerolog bridge — pass this to Wails via Options.Logger so Wails'
// internal logs go through the same zerolog pipeline (file + console).
// ---------------------------------------------------------------------------

type wailsSlogHandler struct {
	logger *zerolog.Logger
	attrs  []slog.Attr
}

// NewSlogHandler returns an slog.Handler that forwards all records to zerolog.
// If a separate Wails logger was configured via Config.WailsFile, records are
// written there; otherwise they share the global application logger.
//
//	app := application.New(application.Options{
//	    Logger: slog.New(logger.NewSlogHandler()),
//	})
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

	// Add slog attributes as zerolog fields
	r.Attrs(func(a slog.Attr) bool {
		if a.Equal(slog.Attr{}) {
			return true
		}
		evt = addSlogAttr(evt, a)
		return true
	})

	// Include handler-level attrs (set via WithAttrs)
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

func (h *wailsSlogHandler) WithGroup(name string) slog.Handler {
	return h
}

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
