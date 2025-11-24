package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"mygo/internal/auth"
	"mygo/internal/chat"
	"mygo/internal/storage"
)

type Handler struct {
	auth    *auth.Manager
	chat    *chat.Service
	storage storage.Service
}

func NewHandler(auth *auth.Manager, chat *chat.Service, storage storage.Service) *Handler {
	return &Handler{auth: auth, chat: chat, storage: storage}
}

func (h *Handler) Register(r *gin.Engine) {
	r.POST("/login", h.login)
	r.GET("/healthz", h.health)

	authGroup := r.Group("/", h.authMiddleware)
	{
		authGroup.GET("/history/:room", h.history)
		authGroup.POST("/upload", h.upload)
		authGroup.POST("/read", h.readReceipt)
	}
}

func (h *Handler) login(c *gin.Context) {
	var req struct {
		UserID string `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, err := h.auth.IssueToken(req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) history(c *gin.Context) {
	room := c.Param("room")
	limit, _ := strconv.Atoi(c.Query("limit"))
	msgs, err := h.chat.List(c.Request.Context(), room, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"messages": msgs})
}

func (h *Handler) upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	url, err := h.storage.Save(c.Request.Context(), file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": url})
}

func (h *Handler) readReceipt(c *gin.Context) {
	var req chat.ReadReceipt
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.chat.Read(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusOK)
}

func (h *Handler) authMiddleware(c *gin.Context) {
	token := c.GetHeader("Authorization")
	userID, err := h.auth.ParseToken(token)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}
	c.Set("user_id", userID)
	c.Next()
}

