package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"net"
	"net/rpc"
	"os"
	"strings"
	"sync"
	"time"
)

// ChatMessage represents a single chat message
type ChatMessage struct {
	Author    string
	Text      string
	Timestamp time.Time
}

// ChatServer handles chat operations and stores history
type ChatServer struct {
	mu      sync.Mutex
	history []ChatMessage
}

// SendMessage adds a message to the chat history and returns updated history
func (s *ChatServer) SendMessage(msg ChatMessage, reply *[]ChatMessage) error {
	if msg.Author == "" {
		return errors.New("author is required")
	}
	if msg.Text == "" {
		return errors.New("text is required")
	}
	if msg.Timestamp.IsZero() {
		msg.Timestamp = time.Now()
	}

	s.mu.Lock()
	s.history = append(s.history, msg)
	h := make([]ChatMessage, len(s.history))
	copy(h, s.history)
	s.mu.Unlock()

	// Print message on the server side
	timeStr := msg.Timestamp.Format("15:04:05")
	if msg.Author == "System" {
		fmt.Printf("\033[35m[%s] %s\033[0m\n", timeStr, msg.Text) // Magenta for system
	} else {
		fmt.Printf("\033[33m[%s]\033[0m \033[32m%s:\033[0m %s\n", timeStr, msg.Author, msg.Text)
	}

	*reply = h
	return nil
}

// GetHistory returns the full chat history
func (s *ChatServer) GetHistory(_ struct{}, reply *[]ChatMessage) error {
	s.mu.Lock()
	h := make([]ChatMessage, len(s.history))
	copy(h, s.history)
	s.mu.Unlock()

	*reply = h
	return nil
}

func main() {
	port := os.Getenv("CHAT_PORT")
	if port == "" {
		port = "1234"
	}

	chat := new(ChatServer)
	if err := rpc.Register(chat); err != nil {
		log.Fatalf("register error: %v", err)
	}

	l, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("listen error: %v", err)
	}
	fmt.Printf("\n\033[32m💬 Chat server running on port %s...\033[0m\n", port)
	fmt.Println("Type 'exit' to stop the server or 'clear' to clear the chat history.")

	// Handle console commands
	go func() {
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			command := strings.ToLower(strings.TrimSpace(sc.Text()))
			switch command {
			case "exit":
				fmt.Println("🛑 Shutting down server...")
				l.Close()
				return
			case "clear":
				chat.mu.Lock()
				chat.history = nil
				chat.mu.Unlock()
				fmt.Println("🧹 Chat history cleared.")
			default:
				fmt.Println("Unknown command. Available: exit | clear")
			}
		}
	}()

	// Accept incoming RPC connections
	for {
		conn, err := l.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				break
			}
			log.Printf("accept error: %v", err)
			continue
		}
		go rpc.ServeConn(conn)
	}
}
