package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/lvdalves/neoway-backend/internal/models"
)

type DocumentRepository struct {
	db *sql.DB
}

func NewDocumentRepository(db *sql.DB) *DocumentRepository {
	return &DocumentRepository{db: db}
}

func (r *DocumentRepository) Create(document *models.Document) error {
	query := `
		INSERT INTO documents (number, blocklisted)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(query, document.Number, document.Blocklisted).
		Scan(&document.ID, &document.CreatedAt, &document.UpdatedAt)

	if err != nil {
		return fmt.Errorf("error creating document: %w", err)
	}

	return nil
}

func (r *DocumentRepository) GetByID(id int) (*models.Document, error) {
	query := `
		SELECT id, number, blocklisted, created_at, updated_at
		FROM documents
		WHERE id = $1
	`

	document := &models.Document{}
	err := r.db.QueryRow(query, id).Scan(
		&document.ID,
		&document.Number,
		&document.Blocklisted,
		&document.CreatedAt,
		&document.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("document not found")
	}

	if err != nil {
		return nil, fmt.Errorf("error getting document: %w", err)
	}

	return document, nil
}

func (r *DocumentRepository) GetByNumber(number string) (*models.Document, error) {
	query := `
		SELECT id, number, blocklisted, created_at, updated_at
		FROM documents
		WHERE number = $1
	`

	document := &models.Document{}
	err := r.db.QueryRow(query, number).Scan(
		&document.ID,
		&document.Number,
		&document.Blocklisted,
		&document.CreatedAt,
		&document.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("document not found")
	}

	if err != nil {
		return nil, fmt.Errorf("error getting document: %w", err)
	}

	return document, nil
}

func (r *DocumentRepository) List(page, pageSize int, filters map[string]interface{}, orderBy, orderDir string) ([]models.Document, int, error) {
	var whereClauses []string
	var args []interface{}
	argPosition := 1

	// Aplica filtros
	if blocklisted, ok := filters["blocklisted"].(bool); ok {
		whereClauses = append(whereClauses, fmt.Sprintf("blocklisted = $%d", argPosition))
		args = append(args, blocklisted)
		argPosition++
	}

	if search, ok := filters["search"].(string); ok && search != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("number LIKE $%d", argPosition))
		args = append(args, "%"+search+"%")
		argPosition++
	}

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	// Conta total de registros
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM documents %s", whereClause)
	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error counting documents: %w", err)
	}

	// Valida ordenação
	validColumns := map[string]bool{
		"id":          true,
		"number":      true,
		"blocklisted": true,
		"created_at":  true,
		"updated_at":  true,
	}

	if !validColumns[orderBy] {
		orderBy = "id"
	}

	if orderDir != "ASC" && orderDir != "DESC" {
		orderDir = "ASC"
	}

	// Query principal
	offset := (page - 1) * pageSize
	query := fmt.Sprintf(`
		SELECT id, number, blocklisted, created_at, updated_at
		FROM documents
		%s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d
	`, whereClause, orderBy, orderDir, argPosition, argPosition+1)

	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("error listing documents: %w", err)
	}
	defer rows.Close()

	var documents []models.Document
	for rows.Next() {
		var doc models.Document
		err := rows.Scan(
			&doc.ID,
			&doc.Number,
			&doc.Blocklisted,
			&doc.CreatedAt,
			&doc.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("error scanning document: %w", err)
		}
		documents = append(documents, doc)
	}

	return documents, total, nil
}

func (r *DocumentRepository) Update(id int, blocklisted bool) error {
	query := `
		UPDATE documents
		SET blocklisted = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`

	result, err := r.db.Exec(query, blocklisted, id)
	if err != nil {
		return fmt.Errorf("error updating document: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("document not found")
	}

	return nil
}

func (r *DocumentRepository) Delete(id int) error {
	query := `DELETE FROM documents WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error deleting document: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("document not found")
	}

	return nil
}
