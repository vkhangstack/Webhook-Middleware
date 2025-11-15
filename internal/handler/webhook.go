package handler

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/vkhangstack/webhook-middleware/internal/database"
	"github.com/vkhangstack/webhook-middleware/internal/logger"
	"github.com/vkhangstack/webhook-middleware/internal/validator"
	"github.com/vkhangstack/webhook-middleware/internal/zalo"
	"github.com/vkhangstack/webhook-middleware/pkg/models"
)

// WebhookHandler handles incoming webhook requests
type WebhookHandler struct {
	logger            *logger.LogstashLogger
	zaloClient        *zalo.Client
	adminOperatorRepo *database.AdminOperatorRepository
}

// NewWebhookHandler creates a new webhook handler
func NewWebhookHandler(logger *logger.LogstashLogger, zaloClient *zalo.Client, adminOperatorRepo *database.AdminOperatorRepository) *WebhookHandler {
	return &WebhookHandler{
		logger:            logger,
		zaloClient:        zaloClient,
		adminOperatorRepo: adminOperatorRepo,
	}
}

// HandleWebhook processes incoming webhook events containing admin operator data
func (h *WebhookHandler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		h.respondError(w, http.StatusMethodNotAllowed, "Method not allowed", "", r.RemoteAddr)
		return
	}

	// Limit request body size to 1MB to prevent DoS
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB

	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "Failed to read request body", "", r.RemoteAddr)
		return
	}
	defer r.Body.Close()

	var payload models.WebhookEvent
	// Parse the admin operator data
	if err := json.Unmarshal(body, &payload); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid JSON payload", "", r.RemoteAddr)
		return
	}

	requestId := uuid.NewString()

	h.logger.LogWebhookEvent(&payload, r.RemoteAddr, http.StatusOK, "Webhook received successfully")
	// Initialize validator
	payload.Type = validator.EscapeString(payload.Type)

	// Respond with success
	response := models.WebhookResponse{
		Success:     true,
		Message:     "Webhook received successfully",
		RequestId:   requestId,
		RequestTime: time.Now().UTC().Unix(),
	}

	h.respondJSON(w, http.StatusOK, response)
}

// HealthCheck handles health check requests
func (h *WebhookHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"service":   "webhook-middleware",
	}

	h.respondJSON(w, http.StatusOK, response)
}

// respondJSON sends a JSON response
func (h *WebhookHandler) respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

// respondError sends an error response and logs it
func (h *WebhookHandler) respondError(w http.ResponseWriter, statusCode int, message, eventID, remoteAddr string) {
	response := models.WebhookResponse{
		Success:   false,
		Message:   message,
		RequestId: eventID,
	}

	// Log the error
	h.logger.LogError(message, nil, map[string]interface{}{
		"status_code": statusCode,
		"remote_addr": remoteAddr,
	})

	h.respondJSON(w, statusCode, response)
}
