package websocket

import (
    "log"
    "net/http"
    "github.com/gorilla/websocket"
    "openclaw-gui/pkg/logger"
)

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool { return true },
}

type Hub struct {
    clients    map[*websocket.Conn]bool
    broadcast  chan []byte
    register   chan *websocket.Conn
    unregister chan *websocket.Conn
    logger     *logger.Logger
}

func NewHub() *Hub {
    return &Hub{
        clients:   make(map[*websocket.Conn]bool),
        broadcast: make(chan []byte, 256),
        register:  make(chan *websocket.Conn),
        unregister: make(chan *websocket.Conn),
        logger:    logger.NewZerolog(),
    }
}

func (h *Hub) Run() {
    for {
        select {
        case c := <-h.register:
            h.clients[c] = true
            h.logger.Debug().Msg("WebSocket client connected")
        case c := <-h.unregister:
            if _, ok := h.clients[c]; ok {
                delete(h.clients, c)
                c.Close()
            }
        case msg := <-h.broadcast:
            for c := range h.clients {
                if err := c.WriteMessage(websocket.TextMessage, msg); err != nil {
                    c.Close()
                    delete(h.clients, c)
                }
            }
        }
    }
}

func (h *Hub) Broadcast(msg []byte) {
    h.broadcast <- msg
}

func HandleWebSocket(r *http.Request, w http.ResponseWriter, hub *Hub) {
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Println("WebSocket upgrade error:", err)
        return
    }
    hub.register <- conn
    defer func() { hub.unregister <- conn }()
    for {
        // Read loop (optional - currently unused)
        if _, _, err := conn.ReadMessage(); err != nil {
            break
        }
    }
}
