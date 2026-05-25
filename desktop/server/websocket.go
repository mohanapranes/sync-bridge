package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"syncbridge/crypto"
	"syncbridge/models"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Server struct {
	token  string
	port   int
	cipher *crypto.Cipher
	mu     sync.RWMutex
	conns  map[*websocket.Conn]struct{}

	OnNotification func(models.NotificationPayload)
	OnClipboard    func(models.ClipboardPayload)
	OnBattery      func(models.BatteryPayload)
	OnDND          func(models.DNDPayload)
	OnMediaInfo    func(models.MediaInfoPayload)
	OnFileOffer    func(*websocket.Conn, models.FileOfferPayload)
	OnFileChunk    func(*websocket.Conn, models.FileChunkPayload)
	OnFileComplete func(*websocket.Conn, models.FileCompletePayload)
	OnConnect      func()
	OnDisconnect   func()
}

func New(token string, port int) (*Server, error) {
	c, err := crypto.NewCipher(token)
	if err != nil {
		return nil, err
	}
	return &Server{
		token:  token,
		port:   port,
		cipher: c,
		conns:  make(map[*websocket.Conn]struct{}),
	}, nil
}

func (s *Server) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", s.handleWS)
	return http.ListenAndServe(fmt.Sprintf(":%d", s.port), mux)
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("token") != s.token {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade: %v", err)
		return
	}
	defer conn.Close()

	s.mu.Lock()
	s.conns[conn] = struct{}{}
	s.mu.Unlock()

	log.Printf("phone connected from %s", conn.RemoteAddr())
	if s.OnConnect != nil {
		s.OnConnect()
	}

	s.send(conn, models.Message{
		Type:      models.TypePairAck,
		Timestamp: time.Now().UnixMilli(),
	})

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		s.route(conn, data)
	}

	s.mu.Lock()
	delete(s.conns, conn)
	s.mu.Unlock()

	log.Printf("phone disconnected")
	if s.OnDisconnect != nil {
		s.OnDisconnect()
	}
}

func (s *Server) route(conn *websocket.Conn, data []byte) {
	plain, err := s.cipher.Decrypt(data)
	if err != nil {
		log.Printf("decrypt: %v", err)
		return
	}

	var msg models.Message
	if err := json.Unmarshal(plain, &msg); err != nil {
		log.Printf("unmarshal: %v", err)
		return
	}

	switch msg.Type {
	case models.TypeNotification:
		if s.OnNotification != nil {
			var p models.NotificationPayload
			if json.Unmarshal(msg.Payload, &p) == nil {
				s.OnNotification(p)
			}
		}
	case models.TypeClipboard:
		if s.OnClipboard != nil {
			var p models.ClipboardPayload
			if json.Unmarshal(msg.Payload, &p) == nil {
				s.OnClipboard(p)
			}
		}
	case models.TypeBattery:
		if s.OnBattery != nil {
			var p models.BatteryPayload
			if json.Unmarshal(msg.Payload, &p) == nil {
				s.OnBattery(p)
			}
		}
	case models.TypeDNDStatus:
		if s.OnDND != nil {
			var p models.DNDPayload
			if json.Unmarshal(msg.Payload, &p) == nil {
				s.OnDND(p)
			}
		}
	case models.TypeMediaInfo:
		if s.OnMediaInfo != nil {
			var p models.MediaInfoPayload
			if json.Unmarshal(msg.Payload, &p) == nil {
				s.OnMediaInfo(p)
			}
		}
	case models.TypeFileOffer:
		if s.OnFileOffer != nil {
			var p models.FileOfferPayload
			if json.Unmarshal(msg.Payload, &p) == nil {
				s.OnFileOffer(conn, p)
			}
		}
	case models.TypeFileChunk:
		if s.OnFileChunk != nil {
			var p models.FileChunkPayload
			if json.Unmarshal(msg.Payload, &p) == nil {
				s.OnFileChunk(conn, p)
			}
		}
	case models.TypeFileComplete:
		if s.OnFileComplete != nil {
			var p models.FileCompletePayload
			if json.Unmarshal(msg.Payload, &p) == nil {
				s.OnFileComplete(conn, p)
			}
		}
	case models.TypePing:
		s.send(conn, models.Message{Type: models.TypePong, Timestamp: time.Now().UnixMilli()})
	}
}

func (s *Server) send(conn *websocket.Conn, msg models.Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	enc, err := s.cipher.Encrypt(data)
	if err != nil {
		return err
	}
	return conn.WriteMessage(websocket.BinaryMessage, enc)
}

// Send sends a message to a specific connection.
func (s *Server) Send(conn *websocket.Conn, msg models.Message) error {
	return s.send(conn, msg)
}

// Broadcast sends a message to all connected phones.
func (s *Server) Broadcast(msg models.Message) {
	s.mu.RLock()
	conns := make([]*websocket.Conn, 0, len(s.conns))
	for c := range s.conns {
		conns = append(conns, c)
	}
	s.mu.RUnlock()

	for _, c := range conns {
		if err := s.send(c, msg); err != nil {
			log.Printf("broadcast: %v", err)
		}
	}
}

// ConnectedCount returns number of connected phones.
func (s *Server) ConnectedCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.conns)
}
