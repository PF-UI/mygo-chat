package main

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/websocket"

	"mygo/internal/auth"
	"mygo/internal/chat"
	"mygo/internal/config"
	"mygo/internal/ws"
	"mygo/pkg/database"
	"mygo/pkg/logger"
	"mygo/pkg/redis"
)

var upgrader = &websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log := logger.New("ws")

	rdb, err := redis.NewClient(cfg.RedisAddr, cfg.RedisPassword)
	if err != nil {
		panic(err)
	}

	db, err := database.Connect(cfg.DatabaseDriver, cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	var repo chat.Repository
	switch cfg.DatabaseDriver {
	case "pgx", "postgres":
		repo = chat.NewPostgresRepository(db)
	default:
		repo = chat.NewMySQLRepository(db)
	}
	bus := ws.NewRedisBus(rdb)
	chatSvc := chat.NewService(repo, bus)
	hub := ws.NewHub(chatSvc, log)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	go hub.Run(ctx)
	ws.Bridge(ctx, rdb, hub, log)

	authManager := auth.NewManager(cfg.JWTSecret)

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		userID, err := authManager.ParseToken(token)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("upgrade error: %v", err)
			return
		}
		client := ws.NewClient(userID, hub, conn)
		hub.Register(client)
		go client.Write(ctx)
		client.Read(ctx)
	})

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.WSPort),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("WebSocket listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("ws server error: %v", err)
	}
}
