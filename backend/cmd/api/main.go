package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/lvdalves/neoway-backend/internal/database"
	"github.com/lvdalves/neoway-backend/internal/handlers"
	"github.com/lvdalves/neoway-backend/internal/repository"
	"github.com/lvdalves/neoway-backend/internal/service"

	_ "github.com/lvdalves/neoway-backend/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Neoway API
// @version 1.0
// @description API para gerenciamento de CPF/CNPJ com blocklist
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@neoway.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api
// @schemes http

func main() {
	// Carrega variáveis de ambiente
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Conecta ao banco de dados
	if err := database.Connect(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Cria as tabelas
	if err := database.CreateTables(); err != nil {
		log.Fatalf("Failed to create tables: %v", err)
	}

	// Inicializa repositórios, serviços e handlers
	documentRepo := repository.NewDocumentRepository(database.DB)
	documentService := service.NewDocumentService(documentRepo)
	documentHandler := handlers.NewDocumentHandler(documentService)
	statusHandler := handlers.NewStatusHandler()

	// Configura o router
	router := gin.Default()

	// Configura CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:8080"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Rotas da API
	api := router.Group("/api")
	{
		// Status endpoint
		api.GET("/status", statusHandler.GetStatus)

		// Document endpoints
		documents := api.Group("/documents")
		{
			documents.POST("", documentHandler.Create)
			documents.GET("", documentHandler.List)
			documents.GET("/:id", documentHandler.GetByID)
			documents.PUT("/:id", documentHandler.Update)
			documents.DELETE("/:id", documentHandler.Delete)
		}
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Inicia o servidor
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
