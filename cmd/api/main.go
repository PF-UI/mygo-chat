package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"mygo/internal/auth"
	"mygo/internal/chat"
	"mygo/internal/config"
	httpapi "mygo/internal/http"
	"mygo/internal/storage"
	"mygo/internal/ws"
	"mygo/pkg/database"
	"mygo/pkg/logger"
	"mygo/pkg/redis"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log := logger.New("api")

	rdb, err := redis.NewClient(cfg.RedisAddr, cfg.RedisPassword)
	if err != nil {
		panic(err)
	}
	if err := redis.HealthCheck(context.Background(), rdb); err != nil {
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

	store, err := storage.NewLocal(cfg.StoragePath)
	if err != nil {
		panic(err)
	}

	authManager := auth.NewManager(cfg.JWTSecret)
	handler := httpapi.NewHandler(authManager, chatSvc, store)

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))
	router.GET("/files/:filename", func(c *gin.Context) {
		filename := filepath.Base(c.Param("filename"))
		if filename == "" {
			c.Status(http.StatusNotFound)
			return
		}
		path := filepath.Join(cfg.StoragePath, filename)
		if _, err := os.Stat(path); err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.File(path)
	})
	router.GET("/files/by-name/:name", func(c *gin.Context) {
		name := c.Param("name")
		if name == "" {
			c.Status(http.StatusNotFound)
			return
		}
		safe := filepath.Base(name)
		tryPaths := []string{
			filepath.Join(cfg.StoragePath, safe),
		}

		patterns := []string{
			filepath.Join(cfg.StoragePath, fmt.Sprintf("*_%s", safe)),
			filepath.Join(cfg.StoragePath, fmt.Sprintf("*%s", safe)),
		}
		for _, pattern := range patterns {
			if matches, err := filepath.Glob(pattern); err == nil && len(matches) > 0 {
				tryPaths = append(tryPaths, matches...)
			}
		}

		for i := len(tryPaths) - 1; i >= 0; i-- {
			if _, err := os.Stat(tryPaths[i]); err == nil {
				c.File(tryPaths[i])
				return
			}
		}
		log.Printf("file by-name not found: %s tried %v", safe, tryPaths)
		c.Status(http.StatusNotFound)
	})
	handler.Register(router)

	address := fmt.Sprintf(":%d", cfg.HTTPPort)
	log.Printf("API listening on %s", address)
	if err := router.Run(address); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
