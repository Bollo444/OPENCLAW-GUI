package channels
import "openclaw-gui/pkg/logger"

type TelegramAdapter struct{ logger *logger.Logger }
func NewTelegram(cfg *config.Config, l *logger.Logger) *TelegramAdapter { return &TelegramAdapter{logger: l} }
func (a *TelegramAdapter) Start() error { return nil }
func (a *TelegramAdapter) Stop() {}
