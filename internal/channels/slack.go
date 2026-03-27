package channels
import "openclaw-gui/pkg/logger"

type $(tr '[:lower:]' '[:upper:]' <<< ${ch:0:1}${ch:1})Adapter struct{ logger *logger.Logger }
func New$(tr '[:lower:]' '[:upper:]' <<< ${ch:0:1}${ch:1})(cfg *config.Config, l *logger.Logger) *$(tr '[:lower:]' '[:upper:]' <<< ${ch:0:1}${ch:1})Adapter { return &$(tr '[:lower:]' '[:upper:]' <<< ${ch:0:1}${ch:1})Adapter{logger: l} }
func (a *$(tr '[:lower:]' '[:upper:]' <<< ${ch:0:1}${ch:1})Adapter) Start() error { return nil }
func (a *$(tr '[:lower:]' '[:upper:]' <<< ${ch:0:1}${ch:1})Adapter) Stop() {}
