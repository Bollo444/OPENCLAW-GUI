package logger

import (
    "github.com/rs/zerolog"
    "io"
    "os"
)

type Logger struct {
    log zerolog.Logger
}

func NewZerolog() *Logger {
    zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMs
    l := &Logger{log: *zerolog.New(os.Stdout).With().Timestamp().Logger()}
    return l
}

func (l *Logger) Info() *zerolog.Event { return l.log.Info() }
func (l *Logger) Debug() *zerolog.Event { return l.log.Debug() }
func (l *Logger) Warn() *zerolog.Event { return l.log.Warn() }
func (l *Logger) Error() *zerolog.Event { return l.log.Error() }
func (l *Logger) Fatal() *zerolog.Event { return l.log.Fatal() }

func (l *Logger) SetOutput(w io.Writer) { l.log = *zerolog.New(w).With().Timestamp().Logger() }
