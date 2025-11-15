package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/vkhangstack/webhook-middleware/pkg/models"
)

// AdminOperatorRepository handles database operations for admin operators
type AdminOperatorRepository struct {
	db *DB
}

// NewAdminOperatorRepository creates a new admin operator repository
func NewAdminOperatorRepository(db *DB) *AdminOperatorRepository {
	return &AdminOperatorRepository{db: db}
}

// Save saves or updates an admin operator in the database
func (r *AdminOperatorRepository) Save(operator *models.AdminOperator) error {
	now := time.Now()

	// Check if operator exists
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM admin_operator WHERE id = ?)", operator.ID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to check if operator exists: %w", err)
	}

	if exists {
		// Update existing operator
		query := `
			UPDATE admin_operator
			SET zalo_id = ?, name = ?, avatar_url = ?, updated_at = ?
			WHERE id = ?
		`
		_, err = r.db.Exec(query, operator.ZaloID, operator.Name, operator.AvatarURL, now, operator.ID)
		if err != nil {
			return fmt.Errorf("failed to update admin operator: %w", err)
		}
	} else {
		// Insert new operator
		query := `
			INSERT INTO admin_operator (id, zalo_id, name, avatar_url, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)
		`
		_, err = r.db.Exec(query, operator.ID, operator.ZaloID, operator.Name, operator.AvatarURL, now, now)
		if err != nil {
			return fmt.Errorf("failed to insert admin operator: %w", err)
		}
	}

	return nil
}

// GetByID retrieves an admin operator by ID
func (r *AdminOperatorRepository) GetByID(id string) (*models.AdminOperator, error) {
	query := `
		SELECT id, zalo_id, name, avatar_url, created_at, updated_at
		FROM admin_operator
		WHERE id = ?
	`

	var operator models.AdminOperator
	err := r.db.QueryRow(query, id).Scan(
		&operator.ID,
		&operator.ZaloID,
		&operator.Name,
		&operator.AvatarURL,
		&operator.CreatedAt,
		&operator.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("admin operator not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get admin operator: %w", err)
	}

	return &operator, nil
}

// GetByZaloID retrieves an admin operator by Zalo ID
func (r *AdminOperatorRepository) GetByZaloID(zaloID string) (*models.AdminOperator, error) {
	query := `
		SELECT id, zalo_id, name, avatar_url, created_at, updated_at
		FROM admin_operator
		WHERE zalo_id = ?
	`

	var operator models.AdminOperator
	err := r.db.QueryRow(query, zaloID).Scan(
		&operator.ID,
		&operator.ZaloID,
		&operator.Name,
		&operator.AvatarURL,
		&operator.CreatedAt,
		&operator.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("admin operator not found with zalo_id: %s", zaloID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get admin operator: %w", err)
	}

	return &operator, nil
}

// GetAll retrieves all admin operators with pagination
func (r *AdminOperatorRepository) GetAll(limit, offset int) ([]*models.AdminOperator, error) {
	query := `
		SELECT id, zalo_id, name, avatar_url, created_at, updated_at
		FROM admin_operator
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query admin operators: %w", err)
	}
	defer rows.Close()

	return r.scanOperators(rows)
}

// Count returns the total number of admin operators
func (r *AdminOperatorRepository) Count() (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM admin_operator").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count admin operators: %w", err)
	}
	return count, nil
}

// Delete deletes an admin operator by ID
func (r *AdminOperatorRepository) Delete(id string) error {
	query := "DELETE FROM admin_operator WHERE id = ?"
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete admin operator: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("admin operator not found: %s", id)
	}

	return nil
}

// scanOperators scans rows into admin operators
func (r *AdminOperatorRepository) scanOperators(rows *sql.Rows) ([]*models.AdminOperator, error) {
	var operators []*models.AdminOperator

	for rows.Next() {
		var operator models.AdminOperator

		err := rows.Scan(
			&operator.ID,
			&operator.ZaloID,
			&operator.Name,
			&operator.AvatarURL,
			&operator.CreatedAt,
			&operator.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan admin operator: %w", err)
		}

		operators = append(operators, &operator)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating admin operators: %w", err)
	}

	return operators, nil
}
