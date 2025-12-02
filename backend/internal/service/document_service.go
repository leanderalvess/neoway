package service

import (
	"fmt"
	"sync/atomic"

	"github.com/lvdalves/neoway-backend/internal/models"
	"github.com/lvdalves/neoway-backend/internal/repository"
	"github.com/lvdalves/neoway-backend/internal/validator"
)

var QueryCounter int64

type DocumentService struct {
	repo *repository.DocumentRepository
}

func NewDocumentService(repo *repository.DocumentRepository) *DocumentService {
	return &DocumentService{repo: repo}
}

func (s *DocumentService) CreateDocument(req *models.CreateDocumentRequest) (*models.Document, error) {
	// Incrementa contador de consultas
	atomic.AddInt64(&QueryCounter, 1)

	// Remove formatação e valida
	cleanNumber := validator.FormatDocument(req.Number)

	if !validator.ValidateDocument(req.Number) {
		return nil, fmt.Errorf("invalid CPF/CNPJ")
	}

	// Verifica se já existe
	existing, _ := s.repo.GetByNumber(cleanNumber)
	if existing != nil {
		return nil, fmt.Errorf("document already exists")
	}

	document := &models.Document{
		Number:      cleanNumber,
		Blocklisted: false,
	}

	err := s.repo.Create(document)
	if err != nil {
		return nil, err
	}

	return document, nil
}

func (s *DocumentService) GetDocument(id int) (*models.Document, error) {
	atomic.AddInt64(&QueryCounter, 1)
	return s.repo.GetByID(id)
}

func (s *DocumentService) ListDocuments(page, pageSize int, filters map[string]interface{}, orderBy, orderDir string) (*models.DocumentListResponse, error) {
	atomic.AddInt64(&QueryCounter, 1)

	if page < 1 {
		page = 1
	}

	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	documents, total, err := s.repo.List(page, pageSize, filters, orderBy, orderDir)
	if err != nil {
		return nil, err
	}

	return &models.DocumentListResponse{
		Documents: documents,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}, nil
}

func (s *DocumentService) UpdateDocument(id int, req *models.UpdateDocumentRequest) (*models.Document, error) {
	atomic.AddInt64(&QueryCounter, 1)

	if req.Blocklisted == nil {
		return nil, fmt.Errorf("blocklisted field is required")
	}

	err := s.repo.Update(id, *req.Blocklisted)
	if err != nil {
		return nil, err
	}

	return s.repo.GetByID(id)
}

func (s *DocumentService) DeleteDocument(id int) error {
	atomic.AddInt64(&QueryCounter, 1)
	return s.repo.Delete(id)
}

func GetQueryCount() int64 {
	return atomic.LoadInt64(&QueryCounter)
}

func ResetQueryCounter() {
	atomic.StoreInt64(&QueryCounter, 0)
}
