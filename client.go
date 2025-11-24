package main

import (
	"bufio"
	"fmt"
	"log"
	"net/rpc"
	"os"
	"strings"
	"time"
)

// ChatMessage represents a chat message structure
type ChatMessage struct {
	Author    string
	Text      string
	Timestamp time.Time
}

// printHistory prints the chat history with timestamps and colored output
func printHistory(history []ChatMessage, currentUser string) {
	fmt.Println("\n--- Chat History ---")
	for _, m := range history {
		timeStr := m.Timestamp.Format("15:04:05") // HH:MM:SS format
		if m.Author == currentUser {
			// Cyan for the current user's messages
			fmt.Printf("\033[36m[%s] You: %s\033[0m\n", timeStr, m.Text)
		} else {
			// Yellow for others' messages
			fmt.Printf("\033[33m[%s] %s: %s\033[0m\n", timeStr, m.Author, m.Text)
		}
	}
	fmt.Println("--------------------")
}

func main() {
	addr := os.Getenv("CHAT_ADDR")
	if addr == "" {
		addr = "localhost:1234"
	}

	client, err := rpc.Dial("tcp", addr)
	if err != nil {
		log.Fatalf("Failed to connect to server at %s: %v", addr, err)
	}
	defer client.Close()

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Anonymous"
	}
	fmt.Printf("\n\033[32mWelcome %s! You've joined the chat.\033[0m\n", name)

	// Announce join event
	joinMsg := ChatMessage{
		Author:    "System",
		Text:      fmt.Sprintf("%s has joined the chat 💬", name),
		Timestamp: time.Now(),
	}
	var history []ChatMessage
	client.Call("ChatServer.SendMessage", joinMsg, &history)
	printHistory(history, name)

	for {
		fmt.Print("Enter message (or 'exit' to quit): ")
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)

		if strings.EqualFold(line, "exit") {
			// Announce leaving
			leaveMsg := ChatMessage{
				Author:    "System",
				Text:      fmt.Sprintf("%s has left the chat 👋", name),
				Timestamp: time.Now(),
			}
			client.Call("ChatServer.SendMessage", leaveMsg, &history)
			fmt.Println("Bye!")
			return
		}
		if line == "" {
			continue
		}

		msg := ChatMessage{
			Author:    name,
			Text:      line,
			Timestamp: time.Now(),
		}

		history = nil
		if err := client.Call("ChatServer.SendMessage", msg, &history); err != nil {
			log.Printf("Server error: %v", err)
			fmt.Println("The server might be down. Try again later.")
			return
		}

		printHistory(history, name)
	}
}
