package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"syncbridge/clipboard"
	"syncbridge/crypto"
	"syncbridge/models"
	"syncbridge/notification"
	"syncbridge/pairing"
	"syncbridge/server"
)

const port = 5173

func main() {
	token, err := crypto.GenerateToken()
	if err != nil {
		log.Fatalf("generate token: %v", err)
	}

	ip := localIP()
	connectURL := fmt.Sprintf("syncbridge://%s:%d?token=%s", ip, port, token)

	fmt.Println("\n╔═══════════════════════════════╗")
	fmt.Println("║         SyncBridge            ║")
	fmt.Println("╚═══════════════════════════════╝")
	fmt.Printf("Token: %s\n\n", token)

	if err := pairing.PrintQR(connectURL); err != nil {
		log.Printf("QR unavailable: %v", err)
	}

	fmt.Printf("Connect URL: %s\n\n", connectURL)

	srv, err := server.New(token, port)
	if err != nil {
		log.Fatalf("create server: %v", err)
	}

	srv.OnConnect = func() {
		log.Println("phone connected")
	}

	srv.OnDisconnect = func() {
		log.Println("phone disconnected")
	}

	srv.OnNotification = func(p models.NotificationPayload) {
		log.Printf("[%s] %s: %s", p.AppName, p.Title, p.Body)
		if err := notification.Show(p.AppName, p.Title, p.Body); err != nil {
			log.Printf("notify: %v", err)
		}
	}

	srv.OnClipboard = func(p models.ClipboardPayload) {
		log.Printf("clipboard sync: %d chars", len(p.Content))
		if err := clipboard.Write(p.Content); err != nil {
			log.Printf("clipboard write: %v", err)
		}
	}

	srv.OnBattery = func(p models.BatteryPayload) {
		charging := ""
		if p.Charging {
			charging = " (charging)"
		}
		log.Printf("battery: %d%%%s", p.Level, charging)
	}

	srv.OnDND = func(p models.DNDPayload) {
		log.Printf("DND: %v", p.Enabled)
	}

	srv.OnMediaInfo = func(p models.MediaInfoPayload) {
		state := "paused"
		if p.Playing {
			state = "playing"
		}
		log.Printf("media: %s — %s [%s]", p.Artist, p.Title, state)
	}

	log.Printf("listening on :%d", port)
	go func() {
		if err := srv.Start(); err != nil {
			log.Fatalf("server: %v", err)
		}
	}()

	go clipboardPushLoop(srv)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down")
}

func clipboardPushLoop(srv *server.Server) {
	var last string
	for {
		time.Sleep(2 * time.Second)
		if srv.ConnectedCount() == 0 {
			continue
		}
		text, err := clipboard.Read()
		if err != nil || text == last || text == "" {
			continue
		}
		last = text
		payload, _ := json.Marshal(models.ClipboardPayload{Content: text})
		srv.Broadcast(models.Message{
			Type:      models.TypeClipboardPush,
			Payload:   payload,
			Timestamp: time.Now().UnixMilli(),
		})
	}
}

func localIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "127.0.0.1"
	}
	defer conn.Close()
	return conn.LocalAddr().(*net.UDPAddr).IP.String()
}
