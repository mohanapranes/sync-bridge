package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"syncbridge/crypto"
	"syncbridge/models"
)

var (
	host  = flag.String("host", "localhost:5173", "server address")
	token = flag.String("token", "", "pairing token (required)")
	mode  = flag.String("mode", "interactive", "interactive | burst | stress")
)

func main() {
	flag.Parse()
	if *token == "" {
		log.Fatal("--token is required")
	}

	cipher, err := crypto.NewCipher(*token)
	if err != nil {
		log.Fatalf("cipher: %v", err)
	}

	url := fmt.Sprintf("ws://%s/ws?token=%s", *host, *token)
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer conn.Close()

	// Receive and decrypt pair_ack
	_, raw, err := conn.ReadMessage()
	if err != nil {
		log.Fatalf("read pair_ack: %v", err)
	}
	plain, err := cipher.Decrypt(raw)
	if err != nil {
		log.Fatalf("decrypt pair_ack: %v", err)
	}
	var ack models.Message
	json.Unmarshal(plain, &ack)
	fmt.Printf("Paired! Server sent: %s\n", ack.Type)

	send := func(msg models.Message) {
		msg.Timestamp = time.Now().UnixMilli()
		data, _ := json.Marshal(msg)
		enc, _ := cipher.Encrypt(data)
		if err := conn.WriteMessage(websocket.BinaryMessage, enc); err != nil {
			log.Printf("send: %v", err)
		}
	}

	switch *mode {
	case "burst":
		runBurst(send)
	case "stress":
		runStress(send)
	default:
		runInteractive(send)
	}
}

func runInteractive(send func(models.Message)) {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("\nCommands: n=notification  c=clipboard  b=battery  m=media  q=quit")
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		switch strings.TrimSpace(scanner.Text()) {
		case "n":
			p, _ := json.Marshal(models.NotificationPayload{
				AppName: "WhatsApp",
				Title:   "Alice",
				Body:    "Hey, are you free tonight?",
				ID:      fmt.Sprintf("notif-%d", rand.Intn(9999)),
			})
			send(models.Message{Type: models.TypeNotification, Payload: p})
			fmt.Println("sent notification")
		case "c":
			p, _ := json.Marshal(models.ClipboardPayload{
				Content: "Copied from phone: " + time.Now().Format(time.RFC3339),
			})
			send(models.Message{Type: models.TypeClipboard, Payload: p})
			fmt.Println("sent clipboard")
		case "b":
			level := 20 + rand.Intn(81)
			p, _ := json.Marshal(models.BatteryPayload{
				Level:    level,
				Charging: rand.Intn(2) == 1,
			})
			send(models.Message{Type: models.TypeBattery, Payload: p})
			fmt.Printf("sent battery %d%%\n", level)
		case "m":
			p, _ := json.Marshal(models.MediaInfoPayload{
				Title:   "Blinding Lights",
				Artist:  "The Weeknd",
				Album:   "After Hours",
				Playing: true,
			})
			send(models.Message{Type: models.TypeMediaInfo, Payload: p})
			fmt.Println("sent media info")
		case "q":
			return
		default:
			fmt.Println("unknown command")
		}
	}
}

func runBurst(send func(models.Message)) {
	apps := []string{"WhatsApp", "Instagram", "Gmail", "Slack", "Twitter"}
	names := []string{"Alice", "Bob", "Charlie", "Dhruv", "Eve"}
	messages := []string{
		"Hey, are you free?",
		"Can we reschedule?",
		"Just shipped v2.0 🚀",
		"Lunch at 1?",
		"Did you see the game?",
	}
	fmt.Println("Sending 10 notifications...")
	for i := 0; i < 10; i++ {
		p, _ := json.Marshal(models.NotificationPayload{
			AppName: apps[rand.Intn(len(apps))],
			Title:   names[rand.Intn(len(names))],
			Body:    messages[rand.Intn(len(messages))],
			ID:      fmt.Sprintf("burst-%d", i),
		})
		send(models.Message{Type: models.TypeNotification, Payload: p})
		fmt.Printf("  sent %d/10\n", i+1)
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Println("Burst done.")
}

func runStress(send func(models.Message)) {
	fmt.Println("Stress mode — sending notifications every 100ms. Ctrl+C to stop.")
	i := 0
	for {
		p, _ := json.Marshal(models.NotificationPayload{
			AppName: "StressTest",
			Title:   fmt.Sprintf("Notification #%d", i),
			Body:    "Stress test message",
			ID:      fmt.Sprintf("stress-%d", i),
		})
		send(models.Message{Type: models.TypeNotification, Payload: p})
		i++
		time.Sleep(100 * time.Millisecond)
	}
}
