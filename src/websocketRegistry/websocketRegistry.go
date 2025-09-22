package websocketRegistry

import (
	"sync"

	"github.com/gofiber/contrib/websocket"
)

var Registry = NewRegistry()

type ConnectionRegistry struct {
	mu          sync.RWMutex
	connections map[string][]*websocket.Conn // userID → slice of connections
}

func NewRegistry() *ConnectionRegistry {
	return &ConnectionRegistry{connections: make(map[string][]*websocket.Conn)}
}

func (r *ConnectionRegistry) Register(userID string, conn *websocket.Conn) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.connections[userID] = append(r.connections[userID], conn)
}

func (r *ConnectionRegistry) Unregister(userID string, conn *websocket.Conn) {
	r.mu.Lock()
	defer r.mu.Unlock()
	conns := r.connections[userID]
	for i, c := range conns {
		if c == conn {
			r.connections[userID] = append(conns[:i], conns[i+1:]...)
			break
		}
	}
	if len(r.connections[userID]) == 0 {
		delete(r.connections, userID)
	}
}

func (r *ConnectionRegistry) BroadcastToUser(userID string, message []byte) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, conn := range r.connections[userID] {
		conn.WriteMessage(websocket.TextMessage, message)
	}
}
