package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/lvdalves/neoway-backend/internal/models"
	"github.com/lvdalves/neoway-backend/internal/service"
)

type DocumentHandler struct {
	service *service.DocumentService
}

func NewDocumentHandler(service *service.DocumentService) *DocumentHandler {
	return &DocumentHandler{service: service}
}

// Create godoc
// @Summary Criar novo documento
// @Description Cria um novo CPF/CNPJ no sistema
// @Tags documents
// @Accept json
// @Produce json
// @Param document body models.CreateDocumentRequest true "Dados do documento"
// @Success 201 {object} models.Document
// @Failure 400 {object} map[string]string
// @Router /documents [post]
func (h *DocumentHandler) Create(c *gin.Context) {
	var req models.CreateDocumentRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	document, err := h.service.CreateDocument(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, document)
}

// GetByID godoc
// @Summary Buscar documento por ID
// @Description Retorna um documento específico pelo ID
// @Tags documents
// @Produce json
// @Param id path int true "ID do documento"
// @Success 200 {object} models.Document
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /documents/{id} [get]
func (h *DocumentHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	document, err := h.service.GetDocument(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, document)
}

// List godoc
// @Summary Listar documentos
// @Description Retorna lista paginada de documentos com filtros opcionais
// @Tags documents
// @Produce json
// @Param page query int false "Número da página" default(1)
// @Param page_size query int false "Tamanho da página" default(10)
// @Param order_by query string false "Campo para ordenação" default(id)
// @Param order_dir query string false "Direção da ordenação (ASC/DESC)" default(ASC)
// @Param blocklisted query boolean false "Filtrar por status de blocklist"
// @Param search query string false "Buscar por número do documento"
// @Success 200 {object} models.DocumentListResponse
// @Failure 500 {object} map[string]string
// @Router /documents [get]
func (h *DocumentHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	orderBy := c.DefaultQuery("order_by", "id")
	orderDir := c.DefaultQuery("order_dir", "ASC")

	filters := make(map[string]interface{})

	// Filtro de blocklist
	if blocklistedStr := c.Query("blocklisted"); blocklistedStr != "" {
		blocklisted, err := strconv.ParseBool(blocklistedStr)
		if err == nil {
			filters["blocklisted"] = blocklisted
		}
	}

	// Filtro de busca por número
	if search := c.Query("search"); search != "" {
		filters["search"] = search
	}

	response, err := h.service.ListDocuments(page, pageSize, filters, orderBy, orderDir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// Update godoc
// @Summary Atualizar documento
// @Description Atualiza um documento existente (geralmente usado para alterar status de blocklist)
// @Tags documents
// @Accept json
// @Produce json
// @Param id path int true "ID do documento"
// @Param document body models.UpdateDocumentRequest true "Dados para atualização"
// @Success 200 {object} models.Document
// @Failure 400 {object} map[string]string
// @Router /documents/{id} [put]
func (h *DocumentHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var req models.UpdateDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	document, err := h.service.UpdateDocument(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, document)
}

// Delete godoc
// @Summary Deletar documento
// @Description Remove um documento do sistema
// @Tags documents
// @Param id path int true "ID do documento"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /documents/{id} [delete]
func (h *DocumentHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	err = h.service.DeleteDocument(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
