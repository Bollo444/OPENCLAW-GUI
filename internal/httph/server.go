package httph

import (
    "embed"
    "encoding/json"
    "net/http"
    "openclaw-gui/internal/config"
    "openclaw-gui/internal/websocket"
    "openclaw-gui/internal/channels"
    "openclaw-gui/pkg/logger"
)

//go:embed ../../web/static/*
var staticFS embed.FS

type Server struct {
    cfg    *config.Config
    hub    *websocket.Hub
    logger *logger.Logger
    chSvc  *channels.Service
}

func NewServer(cfg *config.Config, hub *websocket.Hub, l *logger.Logger) *Server {
    s := &Server{cfg: cfg, hub: hub, logger: l}
    s.chSvc = channels.NewService(cfg, s.broadcast)
    return s
}

func (s *Server) broadcast(msg []byte) {
    s.hub.Broadcast(msg)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    switch r.URL.Path {
    case "/api/config":
        s.handleConfig(w, r)
    case "/api/channels":
        s.handleChannels(w, r)
    case "/ws":
        websocket.HandleWebSocket(r, w, s.hub)
    default:
        if r.URL.Path == "/" || r.URL.Path == "/index.html" {
            data, _ := staticFS.ReadFile("web/static/index.html")
            w.Header().Set("Content-Type", "text/html")
            w.Write(data)
            return
        }
        // serve static files
        p := "web/static" + r.URL.Path
        data, err := staticFS.ReadFile(p)
        if err != nil {
            http.NotFound(w, r)
            return
        }
        ext := r.URL.Path[len(r.URL.Path)-4:]
        switch ext {
        case ".css":
            w.Header().Set("Content-Type", "text/css")
        case ".js":
            w.Header().Set("Content-Type", "application/javascript")
        case ".png":
            w.Header().Set("Content-Type", "image/png")
        default:
            w.Header().Set("Content-Type", "text/plain")
        }
        w.Write(data)
    }
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodGet {
        json.NewEncoder(w).Encode(map[string]interface{}{
            "bind_address": s.cfg.BindAddress,
            "openclaw_host": s.cfg.OpenClawHost,
            "openclaw_port": s.cfg.OpenClawPort,
            "data_dir": s.cfg.DataDir,
            "enable_channels": s.cfg.EnableChannels,
            "credentials": map[string]string{
                "telegram_token":  s.cfg.Credentials.TelegramToken,
                "whatsapp_token":  s.cfg.Credentials.WhatsAppToken,
                "linkedin_token":  s.cfg.Credentials.LinkedInToken,
                "twitter_token":   s.cfg.Credentials.TwitterToken,
                "email_smtp_host": s.cfg.Credentials.EmailSMTPHost,
                "email_username":  s.cfg.Credentials.EmailUsername,
                "sms_twilio_sid":  s.cfg.Credentials.SMSSID,
                "sms_twilio_from": s.cfg.Credentials.SMSFrom,
                "wechat_token":    s.cfg.Credentials.WeChatToken,
                "feishu_token":    s.cfg.Credentials.FeishuToken,
                "slack_token":     s.cfg.Credentials.SlackToken,
                "discord_token":   s.cfg.Credentials.DiscordToken,
            },
        })
        return
    }
    if r.Method == http.MethodPost {
        // Allow updating of channel status and simple settings if needed
        var updates map[string]interface{}
        if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        // For now, just return success - could implement hot-reload
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{"status":"ok"}`))
    }
}

func (s *Server) handleChannels(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
    status := s.chSvc.GetStatus()
    json.NewEncoder(w).Encode(status)
}
