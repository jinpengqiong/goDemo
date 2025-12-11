package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type ChatMessage struct {
	From      string    `json:"from"`
	To        string    `json:"to"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

type Envelope struct {
	Type     string        `json:"type"`               // chat, online, offline, init, error, user_online, user_offline
	From     string        `json:"from,omitempty"`     // sender username
	To       string        `json:"to,omitempty"`       // recipient username
	Content  string        `json:"content,omitempty"`  // message body
	Online   []string      `json:"online,omitempty"`   // current online users
	Offline  []ChatMessage `json:"offline,omitempty"`  // queued offline messages
	Error    string        `json:"error,omitempty"`    // error details
	AckFor   string        `json:"ackFor,omitempty"`   // recipient of ack
	AckAt    time.Time     `json:"ackAt,omitempty"`    // ack timestamp
	Received time.Time     `json:"received,omitempty"` // when message was received by server
}

type userRecord struct {
	username string
	password string
}

type userStore struct {
	mu     sync.RWMutex
	users  map[string]userRecord
	tokens map[string]string // token -> username
}

func newUserStore() *userStore {
	return &userStore{
		users:  make(map[string]userRecord),
		tokens: make(map[string]string),
	}
}

func (s *userStore) register(username, password string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.users[username]; exists {
		return errors.New("user already exists")
	}
	s.users[username] = userRecord{username: username, password: password}
	return nil
}

func (s *userStore) login(username, password string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[username]
	if !ok || u.password != password {
		return "", errors.New("invalid credentials")
	}
	token := uuid.NewString()
	s.tokens[token] = username
	return token, nil
}

func (s *userStore) usernameForToken(token string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.tokens[token]
	return u, ok
}

type client struct {
	username string
	conn     *websocket.Conn
	send     chan Envelope
}

type chatHub struct {
	users          *userStore
	upgrader       websocket.Upgrader
	mu             sync.RWMutex
	clients        map[string]*client       // username -> client
	offline        map[string][]ChatMessage // username -> pending messages
	presenceChange chan struct{}
}

func newChatHub(users *userStore) *chatHub {
	return &chatHub{
		users:    users,
		upgrader: websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }},
		clients:  make(map[string]*client),
		offline:  make(map[string][]ChatMessage),
	}
}

func (h *chatHub) onlineUsers() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	names := make([]string, 0, len(h.clients))
	for name := range h.clients {
		names = append(names, name)
	}
	return names
}

func (h *chatHub) broadcastPresence(event string, username string) {
	msg := Envelope{Type: event, From: username, Online: h.onlineUsers()}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, c := range h.clients {
		select {
		case c.send <- msg:
		default:
			log.Printf("dropping presence to %s: send buffer full", c.username)
		}
	}
}

func (h *chatHub) queueOffline(msg ChatMessage) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.offline[msg.To] = append(h.offline[msg.To], msg)
}

func (h *chatHub) takeOfflineMessages(username string) []ChatMessage {
	h.mu.Lock()
	defer h.mu.Unlock()
	msgs := h.offline[username]
	delete(h.offline, username)
	return msgs
}

func (h *chatHub) handleWS(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	username, ok := h.users.usernameForToken(token)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade error: %v", err)
		return
	}

	c := &client{
		username: username,
		conn:     conn,
		send:     make(chan Envelope, 16),
	}

	h.mu.Lock()
	if existing, exists := h.clients[username]; exists {
		// Replace stale connection to allow quick reconnects (e.g., client /quit then resume).
		log.Printf("replacing existing connection for user %s", username)
		close(existing.send)
		_ = existing.conn.Close()
		delete(h.clients, username)
	}
	h.clients[username] = c
	h.mu.Unlock()

	// Send initial state
	c.send <- Envelope{
		Type:    "init",
		Online:  h.onlineUsers(),
		Offline: h.takeOfflineMessages(username),
	}

	h.broadcastPresence("user_online", username)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go h.writePump(ctx, c)
	h.readPump(ctx, c)
}

func (h *chatHub) writePump(ctx context.Context, c *client) {
	ping := time.NewTicker(20 * time.Second)
	defer func() {
		ping.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			if !ok {
				return
			}
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteJSON(msg); err != nil {
				log.Printf("write error to %s: %v", c.username, err)
				return
			}
		case <-ping.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("ping error to %s: %v", c.username, err)
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

func (h *chatHub) readPump(ctx context.Context, c *client) {
	defer func() {
		h.disconnect(c.username)
		c.conn.Close()
	}()

	c.conn.SetReadLimit(4096)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		var env Envelope
		if err := c.conn.ReadJSON(&env); err != nil {
			log.Printf("read error from %s: %v", c.username, err)
			return
		}
		if env.Type != "chat" {
			c.send <- Envelope{Type: "error", Error: "unknown message type"}
			continue
		}
		env.From = c.username
		env.Received = time.Now()
		h.routeMessage(env)
	}
}

func (h *chatHub) routeMessage(env Envelope) {
	msg := ChatMessage{
		From:      env.From,
		To:        env.To,
		Content:   env.Content,
		Timestamp: env.Received,
	}

	h.mu.RLock()
	recipient := h.clients[env.To]
	h.mu.RUnlock()

	if recipient != nil {
		select {
		case recipient.send <- Envelope{
			Type:     "chat",
			From:     env.From,
			To:       env.To,
			Content:  env.Content,
			Received: env.Received,
		}:
		default:
			log.Printf("recipient channel full, queueing offline for %s", env.To)
			h.queueOffline(msg)
		}
	} else {
		h.queueOffline(msg)
	}

	// Ack to sender
	h.mu.RLock()
	sender := h.clients[env.From]
	h.mu.RUnlock()
	if sender != nil {
		select {
		case sender.send <- Envelope{
			Type:   "ack",
			AckFor: env.To,
			AckAt:  time.Now(),
		}:
		default:
			log.Printf("ack channel full for %s", env.From)
		}
	}
}

func (h *chatHub) disconnect(username string) {
	h.mu.Lock()
	c, ok := h.clients[username]
	if ok {
		delete(h.clients, username)
		close(c.send)
	}
	h.mu.Unlock()
	if ok {
		h.broadcastPresence("user_offline", username)
	}
}

type authRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func registerHandler(store *userStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req authRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
			return
		}
		if req.Username == "" || req.Password == "" {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "username and password required"})
			return
		}
		if err := store.register(req.Username, req.Password); err != nil {
			respondJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"message": "registered"})
	}
}

func loginHandler(store *userStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req authRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
			return
		}
		token, err := store.login(req.Username, req.Password)
		if err != nil {
			respondJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"token": token})
	}
}

func onlineHandler(hub *chatHub) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		respondJSON(w, http.StatusOK, map[string]any{"online": hub.onlineUsers()})
	}
}

func main() {
	store := newUserStore()
	hub := newChatHub(store)

	mux := http.NewServeMux()
	mux.HandleFunc("/register", registerHandler(store))
	mux.HandleFunc("/login", loginHandler(store))
	mux.HandleFunc("/online", onlineHandler(hub))
	mux.HandleFunc("/ws", hub.handleWS)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	log.Println("Chat server listening on :8080")
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}
