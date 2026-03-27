package main

import (
    "log"
    "net/http"
    "openclaw-gui/internal/config"
    "openclaw-gui/internal/httph"
    "openclaw-gui/internal/websocket"
    "openclaw-gui/pkg/logger"
)

func main() {
    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    l := logger.NewZerolog()
    l.Info().Msg("OpenClaw GUI starting")

    hub := websocket.NewHub()
    go hub.Run()

    server := httph.NewServer(cfg, hub, l)

    l.Info().Str("address", cfg.BindAddress).Msg("Server listening")
    if err := http.ListenAndServe(cfg.BindAddress, server); err != nil {
        l.Fatal().Err(err).Msg("Server failed")
    }
}
