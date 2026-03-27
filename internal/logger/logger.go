package logger

import "openclaw-gui/pkg/logger"

type Logger = logger.Logger

func New() *Logger { return logger.NewZerolog() }
