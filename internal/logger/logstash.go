package logger

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/vkhangstack/webhook-middleware/config"
	"github.com/vkhangstack/webhook-middleware/pkg/models"
)

// LogstashLogger handles sending logs to Logstash
type LogstashLogger struct {
	enabled  bool
	host     string
	port     int
	protocol string
	conn     net.Conn
}

// LogEntry represents a log entry to be sent to Logstash
type LogEntry struct {
	Timestamp  string                 `json:"@timestamp"`
	Level      string                 `json:"level"`
	Message    string                 `json:"message"`
	Service    string                 `json:"service"`
	EventType  string                 `json:"event_type,omitempty"`
	EventID    string                 `json:"event_id,omitempty"`
	EventData  map[string]interface{} `json:"event_data,omitempty"`
	RemoteAddr string                 `json:"remote_addr,omitempty"`
	StatusCode int                    `json:"status_code,omitempty"`
	Error      string                 `json:"error,omitempty"`
}

// NewLogstashLogger creates a new Logstash logger
func NewLogstashLogger(cfg config.LogstashConfig) *LogstashLogger {
	logger := &LogstashLogger{
		enabled:  cfg.Enabled,
		host:     cfg.Host,
		port:     cfg.Port,
		protocol: cfg.Protocol,
	}

	if logger.enabled {
		if err := logger.connect(); err != nil {
			log.Printf("Failed to connect to Logstash: %v", err)
		}
	}

	return logger
}

// connect establishes a connection to Logstash
func (l *LogstashLogger) connect() error {
	if !l.enabled {
		return nil
	}

	address := fmt.Sprintf("%s:%d", l.host, l.port)
	conn, err := net.DialTimeout(l.protocol, address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to Logstash at %s: %w", address, err)
	}

	l.conn = conn
	log.Printf("Connected to Logstash at %s", address)
	return nil
}

// LogWebhookEvent logs a webhook event to Logstash
func (l *LogstashLogger) LogWebhookEvent(event *models.WebhookEvent, remoteAddr string, statusCode int, errMsg string) {
	if !l.enabled {
		return
	}

	entry := LogEntry{
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Level:      "info",
		Message:    fmt.Sprintf("Webhook event received: %s", event.Type),
		Service:    "webhook-middleware",
		EventType:  event.Type,
		EventID:    *event.ID,
		EventData:  event.Data,
		RemoteAddr: remoteAddr,
		StatusCode: statusCode,
	}

	if errMsg != "" {
		entry.Level = "error"
		entry.Error = errMsg
	}

	l.send(entry)
}

// LogInfo logs an informational message
func (l *LogstashLogger) LogInfo(message string, fields map[string]interface{}) {
	if !l.enabled {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     "info",
		Message:   message,
		Service:   "webhook-middleware",
		EventData: fields,
	}

	l.send(entry)
}

// LogError logs an error message
func (l *LogstashLogger) LogError(message string, err error, fields map[string]interface{}) {
	if !l.enabled {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     "error",
		Message:   message,
		Service:   "webhook-middleware",
		EventData: fields,
	}

	if err != nil {
		entry.Error = err.Error()
	}

	l.send(entry)
}

// send sends a log entry to Logstash
func (l *LogstashLogger) send(entry LogEntry) {
	if l.conn == nil {
		if err := l.connect(); err != nil {
			log.Printf("Failed to reconnect to Logstash: %v", err)
			return
		}
	}

	data, err := json.Marshal(entry)
	if err != nil {
		log.Printf("Failed to marshal log entry: %v", err)
		return
	}

	// Add newline for Logstash
	data = append(data, '\n')

	// Set write deadline
	if err := l.conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
		log.Printf("Failed to set write deadline: %v", err)
		return
	}

	if _, err := l.conn.Write(data); err != nil {
		log.Printf("Failed to send log to Logstash: %v", err)
		// Close the connection and try to reconnect on next send
		l.conn.Close()
		l.conn = nil
	}
}

// Close closes the connection to Logstash
func (l *LogstashLogger) Close() error {
	if l.conn != nil {
		return l.conn.Close()
	}
	return nil
}
