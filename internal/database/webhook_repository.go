package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/vkhangstack/webhook-middleware/pkg/models"
)

// WebhookRepository handles database operations for webhook events
type WebhookRepository struct {
	db *DB
}

// NewWebhookRepository creates a new webhook repository
func NewWebhookRepository(db *DB) *WebhookRepository {
	return &WebhookRepository{db: db}
}

// Save saves a webhook event to the database
func (r *WebhookRepository) Save(event *models.WebhookEvent, remoteAddr string) error {
	// Marshal the data field to JSON
	dataJSON, err := json.Marshal(event.Data)
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %w", err)
	}

	query := `
		INSERT INTO webhook_events (id, type, timestamp, data, remote_addr)
		VALUES (?, ?, ?, ?, ?)
	`

	_, err = r.db.Exec(
		query,
		event.ID,
		event.Type,
		event.Timestamp,
		string(dataJSON),
		remoteAddr,
	)

	if err != nil {
		return fmt.Errorf("failed to save webhook event: %w", err)
	}

	return nil
}

// GetByID retrieves a webhook event by ID
func (r *WebhookRepository) GetByID(id string) (*models.WebhookEvent, error) {
	query := `
		SELECT id, type, timestamp, data
		FROM webhook_events
		WHERE id = ?
	`

	var event models.WebhookEvent
	var dataJSON string

	err := r.db.QueryRow(query, id).Scan(
		&event.ID,
		&event.Type,
		&event.Timestamp,
		&dataJSON,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("webhook event not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get webhook event: %w", err)
	}

	// Unmarshal the data field
	if err := json.Unmarshal([]byte(dataJSON), &event.Data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal event data: %w", err)
	}

	return &event, nil
}

// GetByType retrieves webhook events by type
func (r *WebhookRepository) GetByType(eventType string, limit int) ([]*models.WebhookEvent, error) {
	query := `
		SELECT id, type, timestamp, data
		FROM webhook_events
		WHERE type = ?
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := r.db.Query(query, eventType, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query webhook events: %w", err)
	}
	defer rows.Close()

	return r.scanEvents(rows)
}

// GetAll retrieves all webhook events with pagination
func (r *WebhookRepository) GetAll(limit, offset int) ([]*models.WebhookEvent, error) {
	query := `
		SELECT id, type, timestamp, data
		FROM webhook_events
		ORDER BY timestamp DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query webhook events: %w", err)
	}
	defer rows.Close()

	return r.scanEvents(rows)
}

// GetByTimeRange retrieves webhook events within a time range
func (r *WebhookRepository) GetByTimeRange(start, end time.Time, limit int) ([]*models.WebhookEvent, error) {
	query := `
		SELECT id, type, timestamp, data
		FROM webhook_events
		WHERE timestamp BETWEEN ? AND ?
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := r.db.Query(query, start, end, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query webhook events: %w", err)
	}
	defer rows.Close()

	return r.scanEvents(rows)
}

// Count returns the total number of webhook events
func (r *WebhookRepository) Count() (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM webhook_events").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count webhook events: %w", err)
	}
	return count, nil
}

// CountByType returns the number of webhook events by type
func (r *WebhookRepository) CountByType(eventType string) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM webhook_events WHERE type = ?", eventType).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count webhook events by type: %w", err)
	}
	return count, nil
}

// Delete deletes a webhook event by ID
func (r *WebhookRepository) Delete(id string) error {
	query := "DELETE FROM webhook_events WHERE id = ?"
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete webhook event: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("webhook event not found: %s", id)
	}

	return nil
}

// DeleteOlderThan deletes webhook events older than the specified time
func (r *WebhookRepository) DeleteOlderThan(olderThan time.Time) (int64, error) {
	query := "DELETE FROM webhook_events WHERE timestamp < ?"
	result, err := r.db.Exec(query, olderThan)
	if err != nil {
		return 0, fmt.Errorf("failed to delete old webhook events: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return rowsAffected, nil
}

// scanEvents scans rows into webhook events
func (r *WebhookRepository) scanEvents(rows *sql.Rows) ([]*models.WebhookEvent, error) {
	var events []*models.WebhookEvent

	for rows.Next() {
		var event models.WebhookEvent
		var dataJSON string

		err := rows.Scan(
			&event.ID,
			&event.Type,
			&event.Timestamp,
			&dataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan webhook event: %w", err)
		}

		// Unmarshal the data field
		if err := json.Unmarshal([]byte(dataJSON), &event.Data); err != nil {
			return nil, fmt.Errorf("failed to unmarshal event data: %w", err)
		}

		events = append(events, &event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating webhook events: %w", err)
	}

	return events, nil
}
