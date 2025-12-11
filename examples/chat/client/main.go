package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type authPayload struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type chatEnvelope struct {
	Type     string    `json:"type"`
	From     string    `json:"from,omitempty"`
	To       string    `json:"to,omitempty"`
	Content  string    `json:"content,omitempty"`
	Online   []string  `json:"online,omitempty"`
	Offline  []message `json:"offline,omitempty"`
	Error    string    `json:"error,omitempty"`
	AckFor   string    `json:"ackFor,omitempty"`
	AckAt    time.Time `json:"ackAt,omitempty"`
	Received time.Time `json:"received,omitempty"`
}

type message struct {
	From      string    `json:"from"`
	To        string    `json:"to"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

func postJSON(baseURL, path string, payload any) (*http.Response, error) {
	body, _ := json.Marshal(payload)
	return http.Post(baseURL+path, "application/json", bytes.NewReader(body))
}

func register(baseURL, user, pass string) error {
	resp, err := postJSON(baseURL, "/register", authPayload{Username: user, Password: pass})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("register failed: %s", resp.Status)
	}
	return nil
}

func login(baseURL, user, pass string) (string, error) {
	resp, err := postJSON(baseURL, "/login", authPayload{Username: user, Password: pass})
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("login failed: %s", resp.Status)
	}
	var data map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}
	return data["token"], nil
}

func printHelp() {
	fmt.Println("Commands:")
	fmt.Println("  /online           show online users")
	fmt.Println("  /quit             exit client")
	fmt.Println("  <user>: <msg>     send message to user")
}

func connectWS(baseURL, token string) (*websocket.Conn, *http.Response, error) {
	wsURL := strings.Replace(baseURL, "http", "ws", 1) + "/ws?token=" + token
	dialer := websocket.Dialer{}
	return dialer.Dial(wsURL, nil)
}

func listen(ctx context.Context, conn *websocket.Conn) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			var env chatEnvelope
			if err := conn.ReadJSON(&env); err != nil {
				log.Printf("read error: %v", err)
				return
			}
			switch env.Type {
			case "init":
				fmt.Printf("online: %v\n", env.Online)
				if len(env.Offline) > 0 {
					fmt.Println("offline messages:")
					for _, m := range env.Offline {
						fmt.Printf("[%s] %s -> %s: %s\n", m.Timestamp.Format(time.RFC822), m.From, m.To, m.Content)
					}
				}
			case "online", "user_online", "user_offline":
				fmt.Printf("presence update: %v\n", env.Online)
			case "chat":
				fmt.Printf("%s: %s\n", env.From, env.Content)
			case "ack":
				fmt.Printf("message delivered to %s at %s\n", env.AckFor, env.AckAt.Format(time.Kitchen))
			case "error":
				fmt.Printf("error from server: %s\n", env.Error)
			default:
				fmt.Printf("event %s: %+v\n", env.Type, env)
			}
		}
	}
}

func fetchOnline(baseURL string) {
	resp, err := http.Get(baseURL + "/online")
	if err != nil {
		fmt.Printf("online error: %v\n", err)
		return
	}
	defer resp.Body.Close()
	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		fmt.Printf("decode error: %v\n", err)
		return
	}
	fmt.Printf("online users: %v\n", payload["online"])
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	baseURL := "http://localhost:8080"
	fmt.Printf("Server base URL [%s]: ", baseURL)
	if input, _ := reader.ReadString('\n'); strings.TrimSpace(input) != "" {
		baseURL = strings.TrimSpace(input)
	}

	fmt.Print("Username: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Print("Password: ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	fmt.Print("Register if new? (y/N): ")
	ans, _ := reader.ReadString('\n')
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(ans)), "y") {
		if err := register(baseURL, username, password); err != nil {
			log.Fatalf("register error: %v", err)
		}
		fmt.Println("registered.")
	}

	token, err := login(baseURL, username, password)
	if err != nil {
		log.Fatalf("login error: %v", err)
	}
	fmt.Println("logged in.")

	conn, _, err := connectWS(baseURL, token)
	if err != nil {
		log.Fatalf("websocket error: %v", err)
	}
	defer conn.Close()
	fmt.Println("connected to chat. Use '<user>: <message>' to chat.")
	printHelp()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go listen(ctx, conn)

	for {
		fmt.Print("> ")
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		switch {
		case line == "/quit":
			return
		case line == "/online":
			fetchOnline(baseURL)
		case line == "":
			continue
		default:
			parts := strings.SplitN(line, ":", 2)
			if len(parts) != 2 {
				fmt.Println("use '<user>: <message>'")
				continue
			}
			to := strings.TrimSpace(parts[0])
			content := strings.TrimSpace(parts[1])
			if err := conn.WriteJSON(chatEnvelope{Type: "chat", To: to, Content: content}); err != nil {
				log.Printf("send error: %v", err)
				return
			}
		}
	}
}

