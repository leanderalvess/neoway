package models

import "time"

type Document struct {
	ID          int       `json:"id"`
	Number      string    `json:"number"`
	Blocklisted bool      `json:"blocklisted"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateDocumentRequest struct {
	Number string `json:"number" binding:"required"`
}

type UpdateDocumentRequest struct {
	Blocklisted *bool `json:"blocklisted"`
}

type DocumentListResponse struct {
	Documents []Document `json:"documents"`
	Total     int        `json:"total"`
	Page      int        `json:"page"`
	PageSize  int        `json:"page_size"`
}
