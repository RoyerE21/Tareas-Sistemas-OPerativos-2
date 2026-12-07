package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

var (
	ctx      = context.Background()
	upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	clients  = make(map[*websocket.Conn]bool)
	mutex    sync.Mutex
	rdb      *redis.Client
)

const validToken = "token-secreto-so2"

func main() {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "redis:6379"
	}
	instanceID := os.Getenv("INSTANCE_ID")
	rdb = redis.NewClient(&redis.Options{Addr: redisAddr})
	go subscribeRedis()

	http.HandleFunc("/ws", handleConnections)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK - " + instanceID))
	})
	log.Printf("[%s] Escuchando en :8080\n", instanceID)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
func handleConnections(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("token") != validToken {
		http.Error(w, "No autorizado", http.StatusUnauthorized)
		return
	}
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer ws.Close()
	mutex.Lock()
	clients[ws] = true
	mutex.Unlock()
	defer func() {
		mutex.Lock()
		delete(clients, ws)
		mutex.Unlock()
	}()
	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			break
		}
		rdb.Publish(ctx, "chat_channel", string(msg))
	}
}

func subscribeRedis() {
	pubsub := rdb.Subscribe(ctx, "chat_channel")
	defer pubsub.Close()
	for msg := range pubsub.Channel() {
		mutex.Lock()
		for client := range clients {
			if err := client.WriteMessage(websocket.TextMessage, []byte(msg.Payload)); err != nil {
				client.Close()
				delete(clients, client)
			}
		}
		mutex.Unlock()
	}
}
